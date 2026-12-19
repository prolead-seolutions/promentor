import { Component, inject, signal, computed, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { HttpClient } from '@angular/common/http';
import { AdminStore } from '../../../core/state/admin.store';
import { ApiAdminRepository } from '../../../core/infrastructure/repositories/api-admin.repository';
import { MentorApplication } from '../../../core/domain/models/admin.model';
import { environment } from '@env/environment';

@Component({
  selector: 'app-admin-applications',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './admin-applications.component.html',
  styleUrl: './admin-applications.component.scss'
})
export class AdminApplicationsComponent implements OnInit {
  readonly store = inject(AdminStore);
  private readonly adminRepo = inject(ApiAdminRepository);
  private readonly http = inject(HttpClient);

  readonly purpleBadgeRequests = signal<any[]>([]);
  readonly purpleBadgeFeeUsd = signal<number>(49);
  readonly savingBadgeFee = signal<boolean>(false);
  readonly badgeActionMsg = signal<string>('');

  readonly selectedStatus = signal<string>('pending');
  readonly searchQuery = signal<string>('');
  readonly selectedApp = signal<MentorApplication | null>(null);
  readonly reviewNote = signal<string>('');
  readonly isReviewing = signal<boolean>(false);
  readonly actionSuccessMsg = signal<string | null>(null);

  readonly filteredApplications = computed(() => {
    let list = this.store.mentorApplications();
    const status = this.selectedStatus();
    if (status !== 'all') {
      list = list.filter(a => a.status === status);
    }
    const q = this.searchQuery().toLowerCase().trim();
    if (q) {
      list = list.filter(a =>
        (a.applicant_name && a.applicant_name.toLowerCase().includes(q)) ||
        (a.applicant_email && a.applicant_email.toLowerCase().includes(q)) ||
        (a.motivation && a.motivation.toLowerCase().includes(q)) ||
        (a.experience_summary && a.experience_summary.toLowerCase().includes(q))
      );
    }
    return list;
  });

  ngOnInit(): void {
    this.store.loadMentorApplications();
    this.loadPurpleBadges();
  }

  loadPurpleBadges(): void {
    this.adminRepo.getPurpleBadgeRequests('all').subscribe({
      next: (res) => {
        this.purpleBadgeRequests.set(res?.requests || []);
        this.purpleBadgeFeeUsd.set(Math.round(((res?.fee_cents ?? 4900) / 100) * 100) / 100);
      },
      error: () => {}
    });
  }

  savePurpleBadgeFee(): void {
    const feeCents = Math.max(0, Math.round((this.purpleBadgeFeeUsd() || 0) * 100));
    this.savingBadgeFee.set(true);
    this.badgeActionMsg.set('');
    this.adminRepo.setPurpleBadgeFee(feeCents).subscribe({
      next: () => {
        this.savingBadgeFee.set(false);
        this.badgeActionMsg.set(`Purple badge fee updated to $${(feeCents / 100).toFixed(2)}.`);
        this.loadPurpleBadges();
      },
      error: () => {
        this.savingBadgeFee.set(false);
        this.badgeActionMsg.set('Failed to update purple badge fee.');
      }
    });
  }

  reviewPurpleBadgeItem(userId: string, action: 'approve' | 'reject'): void {
    this.adminRepo.reviewPurpleBadge(userId, action).subscribe({
      next: () => {
        this.badgeActionMsg.set(action === 'approve'
          ? 'Certification approved. Mentor can now pay the badge fee to activate the purple tick.'
          : 'Certification submission rejected.');
        this.loadPurpleBadges();
      },
      error: () => {
        this.badgeActionMsg.set('Failed to update purple badge status.');
      }
    });
  }

  filterStatus(status: string): void {
    this.selectedStatus.set(status);
  }

  readonly checkIdentity = signal<boolean>(false);
  readonly checkExpertise = signal<boolean>(false);
  readonly checkReferences = signal<boolean>(false);

  openCredentialDocument(app: MentorApplication): void {
    const docId = (app as any).kyc_document_id || app.resume_url;
    if (!docId) return;
    if (docId.startsWith('http://') || docId.startsWith('https://')) {
      window.open(docId, '_blank', 'noopener');
      return;
    }
    const origin = environment.apiUrl.replace(/\/api\/v1\/?$/, '');
    this.http
      .get<any>(`${environment.apiUrl}/users/kyc-document/${encodeURIComponent(docId)}/signed-url`, {
        params: { owner_id: app.user_id }
      })
      .subscribe({
        next: (res) => {
          const signed = (res?.data ?? res)?.signed_url as string | undefined;
          if (!signed) {
            this.actionSuccessMsg.set('Could not generate a signed link for this document.');
            return;
          }
          this.http.get(`${origin}${signed}`, { responseType: 'blob' }).subscribe({
            next: (blob) => window.open(URL.createObjectURL(blob), '_blank', 'noopener'),
            error: () => this.actionSuccessMsg.set('Failed to load identity document (link expired or file missing).')
          });
        },
        error: () => this.actionSuccessMsg.set('Not authorized to access this KYC document.')
      });
  }

  openReviewModal(app: MentorApplication): void {
    this.selectedApp.set(app);
    this.reviewNote.set('');
    this.actionSuccessMsg.set(null);
    this.checkIdentity.set(!!app.resume_url);
    this.checkExpertise.set(!!app.linkedin_url || !!app.experience_summary);
    this.checkReferences.set(false);
  }

  closeReviewModal(): void {
    this.selectedApp.set(null);
  }

  requestMoreInfo(app: MentorApplication): void {
    this.isReviewing.set(true);
    const note = this.reviewNote().trim() || 'Please submit secondary professional credentials and additional portfolio references.';
    this.store.reviewMentorApplication(app.id, 'pending', note, () => {
      this.isReviewing.set(false);
      this.actionSuccessMsg.set(`Information request saved for ${app.applicant_email || 'candidate'}.`);
      setTimeout(() => this.closeReviewModal(), 1200);
    }, () => {
      this.isReviewing.set(false);
      this.actionSuccessMsg.set('Failed to save information request. Please try again.');
    });
  }

  approveApplication(app: MentorApplication): void {
    if (!this.checkIdentity() || !this.checkExpertise()) {
      alert('Please complete the accreditation checks (identity and expertise verification) before approving this mentor.');
      return;
    }
    this.isReviewing.set(true);
    const note = this.reviewNote().trim() || 'Verified credentials, domain track record, and identity.';
    this.store.approveMentorApplication(app.id, note, () => {
      this.isReviewing.set(false);
      this.actionSuccessMsg.set(`Mentor application for ${app.applicant_name || app.applicant_email || 'candidate'} approved! Practice activated.`);
      setTimeout(() => {
        this.closeReviewModal();
        this.store.loadMentorApplications();
      }, 1200);
    }, () => {
      this.isReviewing.set(false);
      this.actionSuccessMsg.set('Approval failed. Please try again.');
    });
  }

  rejectApplication(app: MentorApplication): void {
    this.isReviewing.set(true);
    const note = this.reviewNote().trim() || 'Experience does not meet current platform requirements.';
    this.store.rejectMentorApplication(app.id, note, () => {
      this.isReviewing.set(false);
      this.actionSuccessMsg.set('Application declined. Feedback logged.');
      setTimeout(() => {
        this.closeReviewModal();
        this.store.loadMentorApplications();
      }, 1200);
    }, () => {
      this.isReviewing.set(false);
      this.actionSuccessMsg.set('Rejection failed. Please try again.');
    });
  }
}

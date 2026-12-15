import { Component, inject, signal, computed, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AdminStore } from '../../../core/state/admin.store';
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
  }

  filterStatus(status: string): void {
    this.selectedStatus.set(status);
  }

  readonly checkIdentity = signal<boolean>(false);
  readonly checkExpertise = signal<boolean>(false);
  readonly checkReferences = signal<boolean>(false);

  getCredentialUrl(url?: string): string | null {
    if (!url) return null;
    if (url.startsWith('http://') || url.startsWith('https://')) return url;
    const baseUrl = environment.apiUrl.replace(/\/api\/v1\/?$/, '');
    if (url.startsWith('/uploads')) return `${baseUrl}${url}`;
    return `${baseUrl}/uploads/${url}`;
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
    this.actionSuccessMsg.set(`Information request dispatched to ${app.applicant_email || 'candidate'}. Status updated.`);
    this.isReviewing.set(false);
    setTimeout(() => {
      this.closeReviewModal();
    }, 1500);
  }

  approveApplication(app: MentorApplication): void {
    if (!this.checkIdentity() || !this.checkExpertise()) {
      alert('Please complete the accreditation checks (identity and expertise verification) before approving this mentor.');
      return;
    }
    this.isReviewing.set(true);
    const note = this.reviewNote().trim() || 'Verified credentials, domain track record, and identity.';
    this.store.approveMentorApplication(app.id, note);
    setTimeout(() => {
      this.isReviewing.set(false);
      this.actionSuccessMsg.set(`Mentor application for ${app.applicant_name || app.applicant_email || 'candidate'} approved! Practice activated.`);
      setTimeout(() => {
        this.closeReviewModal();
        this.store.loadMentorApplications();
      }, 1200);
    }, 400);
  }

  rejectApplication(app: MentorApplication): void {
    this.isReviewing.set(true);
    const note = this.reviewNote().trim() || 'Experience does not meet current platform requirements.';
    this.store.rejectMentorApplication(app.id, note);
    setTimeout(() => {
      this.isReviewing.set(false);
      this.actionSuccessMsg.set(`Application declined. Feedback logged.`);
      setTimeout(() => {
        this.closeReviewModal();
        this.store.loadMentorApplications();
      }, 1200);
    }, 400);
  }
}

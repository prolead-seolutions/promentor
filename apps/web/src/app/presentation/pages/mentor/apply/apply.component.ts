import { Component, OnInit, inject, signal } from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AppStore } from '@presentation/state/app.store';
import { RegisterUseCase } from '@core/usecases/auth/auth.usecases';
import { UserRepository } from '@core/domain/repositories/user.repository';
import { ApiClient } from '@core/infrastructure/api/api-client.service';
import { PLATFORM_PRICING_CONFIG } from '@core/config/platform-pricing.config';
import { switchMap, of } from 'rxjs';

@Component({
  selector: 'app-mentor-apply',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './apply.component.html',
  styleUrl: './apply.component.scss'
})
export class MentorApplyComponent implements OnInit {
  private readonly router = inject(Router);
  private readonly store = inject(AppStore);
  private readonly registerUseCase = inject(RegisterUseCase);
  private readonly userRepo = inject(UserRepository);
  private readonly api = inject(ApiClient);

  currentStep = 1;
  totalSteps = 7;
  readonly pricing = PLATFORM_PRICING_CONFIG;
  readonly stepLabels = [
    'Eligibility',
    'Identity',
    'Expertise',
    'Style',
    'Rates',
    'Availability',
    'Review'
  ];

  readonly isLoggedIn = signal<boolean>(false);
  readonly submitting = signal<boolean>(false);
  readonly uploadingKyc = signal<boolean>(false);
  readonly errorMessage = signal<string | null>(null);

  // ID Credential upload state
  readonly idFile = signal<File | null>(null);
  readonly idFileName = signal<string | null>(null);
  readonly idFileSize = signal<string | null>(null);
  readonly kycDocId = signal<string | null>(null);
  readonly uploadedIdUrl = signal<string | null>(null);

  // Form model
  eligibility1 = true;
  eligibility2 = true;
  eligibility3 = true;

  legalName = '';
  email = '';
  password = '';
  idVerified = false;

  role = '';
  company = '';
  linkedin = '';
  reference = '';

  areas: string[] = ['System Design', 'Leadership', 'Architecture'];
  approach = '';

  rate = 140;
  payoutAccount = '';

  daysNotice = '24 hours';
  weeklyHours = '3 blocks (approx. 3-4 hours/week)';

  ngOnInit(): void {
    const user = this.store.currentUser();
    const logged = !!user.id && user.id.length > 0 && user.name !== 'Platform Member' && user.name !== 'Platform Mentee';
    this.isLoggedIn.set(logged);

    if (logged) {
      const emailPrefix = (user.email || '').split('@')[0];
      this.legalName = user.name && user.name !== emailPrefix ? user.name : '';
      this.email = user.email || '';
      this.role = user.title && user.title !== 'Engineering Member' && user.title !== 'Engineering Mentee' ? user.title : '';
      this.company = user.company && user.company !== 'ProMentor' ? user.company : '';
      this.userRepo.getProfile().subscribe({
        next: (prof) => {
          if (prof?.name && prof.name !== emailPrefix && !this.legalName) {
            this.legalName = prof.name;
          }
          if (prof?.title && !this.role) this.role = prof.title;
          if (prof?.company && !this.company) this.company = prof.company;
        },
        error: () => {}
      });
    } else {
      this.role = '';
    }
    this.restoreDraft();
  }

  private draftKey(): string {
    const uid = this.store.currentUser()?.id;
    return uid ? `pm_mentor_apply_draft_${uid}` : 'pm_mentor_apply_draft';
  }

  saveDraft(): void {
    try {
      if (typeof localStorage === 'undefined') return;
      const payload = JSON.stringify({
          currentStep: this.currentStep,
          eligibility1: this.eligibility1,
          eligibility2: this.eligibility2,
          eligibility3: this.eligibility3,
          legalName: this.legalName,
          email: this.email,
          role: this.role,
          company: this.company,
          linkedin: this.linkedin,
          reference: this.reference,
          areas: this.areas,
          approach: this.approach,
          rate: this.rate,
          payoutAccount: this.payoutAccount,
          daysNotice: this.daysNotice,
          weeklyHours: this.weeklyHours,
          idFileName: this.idFileName(),
          idFileSize: this.idFileSize(),
          kycDocId: this.kycDocId()
      });
      localStorage.setItem(this.draftKey(), payload);
      localStorage.setItem('pm_mentor_apply_draft', payload);
    } catch {}
  }

  private restoreDraft(): void {
    try {
      if (typeof localStorage === 'undefined') return;
      const raw = localStorage.getItem(this.draftKey()) || localStorage.getItem('pm_mentor_apply_draft');
      if (!raw) return;
      const d = JSON.parse(raw);
      if (d.currentStep && d.currentStep >= 1 && d.currentStep <= 7) this.currentStep = d.currentStep;
      if (typeof d.eligibility1 === 'boolean') this.eligibility1 = d.eligibility1;
      if (typeof d.eligibility2 === 'boolean') this.eligibility2 = d.eligibility2;
      if (typeof d.eligibility3 === 'boolean') this.eligibility3 = d.eligibility3;
      if (d.legalName) this.legalName = d.legalName;
      if (d.email) this.email = d.email;
      if (d.role) this.role = d.role;
      if (d.company) this.company = d.company;
      if (d.linkedin) this.linkedin = d.linkedin;
      if (d.reference) this.reference = d.reference;
      if (Array.isArray(d.areas)) this.areas = d.areas;
      if (d.approach) this.approach = d.approach;
      if (d.rate) this.rate = d.rate;
      if (d.payoutAccount) this.payoutAccount = d.payoutAccount;
      if (d.daysNotice) this.daysNotice = d.daysNotice;
      if (d.weeklyHours) this.weeklyHours = d.weeklyHours;
      if (d.idFileName) this.idFileName.set(d.idFileName);
      if (d.idFileSize) this.idFileSize.set(d.idFileSize);
      if (d.kycDocId) this.kycDocId.set(d.kycDocId);
    } catch {}
  }

  private clearDraft(): void {
    try {
    try {
      if (typeof localStorage !== 'undefined') {
        localStorage.removeItem(this.draftKey());
        localStorage.removeItem('pm_mentor_apply_draft');
      }
    } catch {}
    } catch {}
  }

  goToCompletedStep(step: number): void {
    if (step < this.currentStep) {
      this.errorMessage.set(null);
      this.currentStep = step;
      this.saveDraft();
    }
  }

  private formatBytes(bytes: number): string {
    if (!bytes || bytes <= 0) return '0 KB';
    const kb = bytes / 1024;
    if (kb >= 1024) return `${(kb / 1024).toFixed(1)} MB`;
    return `${Math.max(1, Math.round(kb))} KB`;
  }

  onFileSelected(event: Event): void {
    const input = event.target as HTMLInputElement;
    if (input.files && input.files.length > 0) {
      const file = input.files[0];
      if (file.size > 10 * 1024 * 1024) {
        this.errorMessage.set('Selected document exceeds 10MB limit. Please upload a smaller file.');
        return;
      }
      this.idFile.set(file);
      this.idFileName.set(file.name);
      this.idFileSize.set(this.formatBytes(file.size));
      this.errorMessage.set(null);

      if (this.isLoggedIn()) {
        this.uploadingKyc.set(true);
        const fd = new FormData();
        fd.append('document', file);
        this.api.post<any>('/users/me/kyc-document', fd).subscribe({
          next: (res) => {
            this.uploadingKyc.set(false);
            const payload = res?.data ?? res;
            if (payload?.doc_id) this.kycDocId.set(payload.doc_id);
            const sizeBytes = Number(payload?.size_bytes) || file.size;
            if (sizeBytes > 0) this.idFileSize.set(this.formatBytes(sizeBytes));
            this.saveDraft();
          },
          error: (err) => {
            this.uploadingKyc.set(false);
            this.errorMessage.set(err?.error?.error || 'Failed to upload identity document. Please try again.');
          }
        });
      } else {
        this.saveDraft();
      }
    }
  }

  removeIdFile(event?: Event): void {
    if (event) {
      event.stopPropagation();
    }
    this.idFile.set(null);
    this.idFileName.set(null);
    this.idFileSize.set(null);
    this.kycDocId.set(null);
    this.uploadedIdUrl.set(null);
    this.saveDraft();
  }

  nextStep(): void {
    this.errorMessage.set(null);

    // Validation per step
    if (this.currentStep === 1) {
      if (!this.eligibility1 || !this.eligibility2 || !this.eligibility3) {
        this.errorMessage.set('Please confirm all eligibility requirements to proceed.');
        return;
      }
    }

    if (this.currentStep === 2) {
      if (!this.legalName.trim()) {
        this.errorMessage.set('Please enter your full legal name.');
        return;
      }
      if (!this.isLoggedIn()) {
        if (!this.email || !this.email.includes('@') || !this.email.includes('.')) {
          this.errorMessage.set('Please enter a valid work email address for your mentor account.');
          return;
        }
        if (!this.password || this.password.length < 10) {
          this.errorMessage.set('Password must be at least 10 characters long.');
          return;
        }
      }
      if (!this.idFile() && !this.kycDocId()) {
        this.errorMessage.set('Please upload your Government ID or Professional Credential document.');
        return;
      }
    }

    if (this.currentStep === 3) {
      if (!this.role.trim()) {
        this.errorMessage.set('Please provide your current role and company.');
        return;
      }
      if (!this.linkedin.trim() || !/^https?:\/\/.+/i.test(this.linkedin.trim())) {
        this.errorMessage.set('Please enter a valid LinkedIn profile URL (starting with https://).');
        return;
      }
      const ref = this.reference.trim();
      if (!ref || ref.length < 5 || !(/\S+@\S+\.\S+|https?:\/\/.+|\S+\s+\S+/.test(ref))) {
        this.errorMessage.set('Please provide a valid professional reference (full name with title, email, or LinkedIn URL).');
        return;
      }
    }

    if (this.currentStep === 5) {
      if (!this.rate || this.rate <= 0) {
        this.errorMessage.set('Please set a valid target session rate.');
        return;
      }
      if (!this.payoutAccount.trim()) {
        this.errorMessage.set('Please enter your payout account (Stripe email or bank routing/account).');
        return;
      }
    }

    if (this.currentStep < this.totalSteps) {
      this.currentStep++;
      this.saveDraft();
    } else {
      this.submitApplication();
    }
  }

  prevStep(): void {
    this.errorMessage.set(null);
    if (this.currentStep > 1) {
      this.currentStep--;
      this.saveDraft();
    } else {
      this.router.navigate(['/mentor/welcome']);
    }
  }

  submitApplication(): void {
    this.submitting.set(true);
    this.errorMessage.set(null);

    const motivation = this.approach || `Mentoring engineers in ${this.areas.join(', ')}`;
    const expSummary = `${this.role || 'Engineering Mentor'} · Focus: ${this.approach || 'Technical Leadership & Architecture'}`;
    const linkedinUrl = this.linkedin ? this.linkedin.trim() : '';

    const uploadFileIfNeeded = () => {
      if (this.kycDocId()) {
        return of({ doc_id: this.kycDocId(), size_bytes: 0 });
      }
      const file = this.idFile();
      if (!file) return of({ doc_id: '' });
      const fd = new FormData();
      fd.append('document', file);
      return this.api.post<any>('/users/me/kyc-document', fd);
    };

    const buildApplyPayload = (docId: string) => ({
      motivation,
      experience_summary: expSummary,
      linkedin_url: linkedinUrl,
      resume_url: docId,
      kyc_document_id: docId,
      current_role: this.role.trim(),
      company: this.company.trim(),
      reference_contact: this.reference.trim(),
      hourly_rate_cents: Math.round((Number(this.rate) || 0) * 100),
      min_notice: this.daysNotice.trim(),
      weekly_commitment: this.weeklyHours.trim(),
      payout_account: this.payoutAccount.trim(),
      mentoring_areas: this.areas.join(', '),
      mentoring_style: this.approach.trim()
    });

    if (!this.isLoggedIn()) {
      // 1. Register mentor user account first
      this.registerUseCase.execute({
        name: this.legalName.trim(),
        email: this.email.trim().toLowerCase(),
        password: this.password,
        role: 'mentor',
        title: this.role.trim() || 'Mentor'
      }).pipe(
        switchMap((session) => {
          this.store.currentUser.set(session.user);
          this.isLoggedIn.set(true);
          // 2. Upload credential document to private KYC store
          return uploadFileIfNeeded();
        }),
        switchMap((uploadRes) => {
          const docId = uploadRes?.doc_id || this.kycDocId() || '';
          if (docId) this.kycDocId.set(docId);
          if (uploadRes?.size_bytes) this.idFileSize.set(this.formatBytes(uploadRes.size_bytes));
          // 3. Submit mentor application to Go backend
          return this.api.post('/users/me/apply-mentor', buildApplyPayload(docId));
        }),
        switchMap(() => {
          // 4. Update profile with custom rate & role
          return this.api.put('/users/me/profile', {
            experience_level: this.role || 'Senior Professional',
            hourly_rate_cents: this.rate * 100,
            bio: motivation
          });
        })
      ).subscribe({
        next: () => {
          this.submitting.set(false);
          this.clearDraft();
          this.store.switchRole('mentor');
          this.store.currentUser.update(u => ({
            ...u,
            role: 'mentor' as const,
            hasMentorApplication: true,
            applicationStatus: 'pending' as const
          }));
          this.router.navigate(['/mentor/submitted']);
        },
        error: (err) => {
          this.submitting.set(false);
          const ref = err?.error?.request_id ? ` (Ref: ${err.error.request_id})` : '';
          const msg = (err?.error?.error || err?.error?.message || 'Failed to submit application. Please check your details.') + ref;
          this.errorMessage.set(msg);
        }
      });
    } else {
      // Already authenticated: upload credential document to private KYC store first
      uploadFileIfNeeded().pipe(
        switchMap((uploadRes) => {
          const docId = uploadRes?.doc_id || this.kycDocId() || '';
          if (docId) this.kycDocId.set(docId);
          if (uploadRes?.size_bytes) this.idFileSize.set(this.formatBytes(uploadRes.size_bytes));
          return this.api.post('/users/me/apply-mentor', buildApplyPayload(docId));
        }),
        switchMap(() => {
          return this.api.put('/users/me/profile', {
            experience_level: this.role || 'Senior Professional',
            hourly_rate_cents: this.rate * 100,
            bio: motivation
          });
        })
      ).subscribe({
        next: () => {
          this.submitting.set(false);
          this.clearDraft();
          this.store.switchRole('mentor');
          this.store.currentUser.update(u => ({
            ...u,
            role: 'mentor' as const,
            hasMentorApplication: true,
            applicationStatus: 'pending' as const
          }));
          this.router.navigate(['/mentor/submitted']);
        },
        error: (err) => {
          this.submitting.set(false);
          const ref = err?.error?.request_id ? ` (Ref: ${err.error.request_id})` : '';
          const msg = err?.error?.error || err?.error?.message || '';
          if (msg.includes('already') || err.status === 200 || err.status === 201) {
            this.clearDraft();
            this.store.switchRole('mentor');
            this.store.currentUser.update(u => ({
              ...u,
              role: 'mentor' as const,
              hasMentorApplication: true,
              applicationStatus: 'pending' as const
            }));
            this.router.navigate(['/mentor/submitted']);
          } else {
            this.errorMessage.set((msg || 'Unable to submit application at this time.') + ref);
          }
        }
      });
    }
  }
}

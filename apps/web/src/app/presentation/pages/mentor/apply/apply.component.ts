import { Component, OnInit, inject, signal } from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AppStore } from '@presentation/state/app.store';
import { RegisterUseCase } from '@core/usecases/auth/auth.usecases';
import { ApiClient } from '@core/infrastructure/api/api-client.service';
import { switchMap, of, catchError } from 'rxjs';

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
  private readonly api = inject(ApiClient);

  currentStep = 1;
  totalSteps = 7;

  readonly isLoggedIn = signal<boolean>(false);
  readonly submitting = signal<boolean>(false);
  readonly errorMessage = signal<string | null>(null);

  // ID Credential upload state
  readonly idFile = signal<File | null>(null);
  readonly idFileName = signal<string | null>(null);
  readonly idFileSize = signal<string | null>(null);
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
      this.legalName = user.name || '';
      this.email = user.email || '';
      this.role = user.title && user.title !== 'Engineering Member' && user.title !== 'Engineering Mentee' ? user.title : '';
      this.company = user.company && user.company !== 'ProMentor' ? user.company : '';
    } else {
      this.role = '';
    }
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

      const sizeKb = file.size / 1024;
      const sizeStr = sizeKb >= 1024 ? `${(sizeKb / 1024).toFixed(1)} MB` : `${Math.round(sizeKb)} KB`;
      this.idFileSize.set(sizeStr);
      this.errorMessage.set(null);
    }
  }

  removeIdFile(event?: Event): void {
    if (event) {
      event.stopPropagation();
    }
    this.idFile.set(null);
    this.idFileName.set(null);
    this.idFileSize.set(null);
    this.uploadedIdUrl.set(null);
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
      if (!this.idFile()) {
        this.errorMessage.set('Please upload your Government ID or Professional Credential document.');
        return;
      }
    }

    if (this.currentStep === 3) {
      if (!this.role.trim()) {
        this.errorMessage.set('Please provide your current role and company.');
        return;
      }
    }

    if (this.currentStep < this.totalSteps) {
      this.currentStep++;
    } else {
      this.submitApplication();
    }
  }

  prevStep(): void {
    this.errorMessage.set(null);
    if (this.currentStep > 1) {
      this.currentStep--;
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
      const file = this.idFile();
      if (!file) return of({ fileUrl: '' });
      const fd = new FormData();
      fd.append('file', file);
      fd.append('attachment', file);
      return this.api.post<any>('/messages/attachment', fd).pipe(
        catchError(() => of({ attachment_url: '', fileUrl: '' }))
      );
    };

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
          // 2. Upload credential document
          return uploadFileIfNeeded();
        }),
        switchMap((uploadRes) => {
          const docUrl = uploadRes?.attachment_url || uploadRes?.fileUrl || this.idFileName() || this.reference.trim();
          // 3. Submit mentor application to Go backend
          return this.api.post('/users/me/apply-mentor', {
            motivation,
            experience_summary: expSummary,
            linkedin_url: linkedinUrl,
            resume_url: docUrl
          });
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
          this.store.switchRole('mentor');
          this.store.currentUser.update(u => {
            const next = { ...u, role: 'mentor' as const, hasMentorApplication: true, applicationStatus: 'pending' as const };
            try { localStorage.setItem('pm_auth_user', JSON.stringify(next)); } catch {}
            return next;
          });
          this.router.navigate(['/mentor/submitted']);
        },
        error: (err) => {
          this.submitting.set(false);
          const msg = err?.error?.error || err?.error?.message || 'Failed to submit application. Please check your credentials.';
          this.errorMessage.set(msg);
        }
      });
    } else {
      // Already authenticated: upload credential document first
      uploadFileIfNeeded().pipe(
        switchMap((uploadRes) => {
          const docUrl = uploadRes?.attachment_url || uploadRes?.fileUrl || this.idFileName() || this.reference.trim();
          return this.api.post('/users/me/apply-mentor', {
            motivation,
            experience_summary: expSummary,
            linkedin_url: linkedinUrl,
            resume_url: docUrl
          });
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
          this.store.switchRole('mentor');
          this.store.currentUser.update(u => {
            const next = { ...u, role: 'mentor' as const, hasMentorApplication: true, applicationStatus: 'pending' as const };
            try { localStorage.setItem('pm_auth_user', JSON.stringify(next)); } catch {}
            return next;
          });
          this.router.navigate(['/mentor/submitted']);
        },
        error: (err) => {
          this.submitting.set(false);
          const msg = err?.error?.error || err?.error?.message || '';
          if (msg.includes('already') || err.status === 200 || err.status === 201) {
            this.store.switchRole('mentor');
            this.store.currentUser.update(u => {
              const next = { ...u, role: 'mentor' as const, hasMentorApplication: true, applicationStatus: 'pending' as const };
              try { localStorage.setItem('pm_auth_user', JSON.stringify(next)); } catch {}
              return next;
            });
            this.router.navigate(['/mentor/submitted']);
          } else {
            this.errorMessage.set(msg || 'Unable to submit application at this time.');
          }
        }
      });
    }
  }
}

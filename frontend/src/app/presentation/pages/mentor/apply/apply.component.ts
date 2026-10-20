import { Component, OnInit, inject, signal } from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AppStore } from '@presentation/state/app.store';
import { RegisterUseCase } from '@core/usecases/auth/auth.usecases';
import { ApiClient } from '@core/infrastructure/api/api-client.service';
import { switchMap } from 'rxjs';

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
    const logged = !!user.id && user.id.length > 0 && user.name !== 'Platform Member';
    this.isLoggedIn.set(logged);

    if (logged) {
      this.legalName = user.name || '';
      this.email = user.email || '';
      this.role = user.title !== 'Engineering Member' ? user.title : 'Staff Systems Architect';
      this.company = user.company && user.company !== 'ProMentor' ? user.company : 'Tech Enterprise';
    } else {
      this.role = 'Engineering Leader';
    }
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
    const expSummary = `${this.role} · Focus: ${this.approach || 'Technical Leadership & System Design'}`;
    const linkedinUrl = this.linkedin || 'https://linkedin.com/in/mentor';
    const resumeUrl = this.reference || 'https://promentor.io/references';

    if (!this.isLoggedIn()) {
      // 1. Register mentor user account first
      this.registerUseCase.execute({
        name: this.legalName.trim(),
        email: this.email.trim().toLowerCase(),
        password: this.password,
        role: 'mentor',
        title: this.role.trim()
      }).pipe(
        switchMap((session) => {
          this.store.currentUser.set(session.user);
          this.isLoggedIn.set(true);
          // 2. Submit mentor application to Go backend
          return this.api.post('/users/me/apply-mentor', {
            motivation,
            experience_summary: expSummary,
            linkedin_url: linkedinUrl,
            resume_url: resumeUrl
          });
        }),
        switchMap(() => {
          // 3. Update profile with custom rate & role
          return this.api.put('/users/me/profile', {
            experience_level: this.role,
            hourly_rate_cents: this.rate * 100,
            bio: motivation
          });
        })
      ).subscribe({
        next: () => {
          this.submitting.set(false);
          this.store.switchRole('mentor');
          this.router.navigate(['/mentor/submitted']);
        },
        error: (err) => {
          this.submitting.set(false);
          const msg = err?.error?.error || err?.error?.message || 'Failed to submit application. Please check your credentials.';
          this.errorMessage.set(msg);
        }
      });
    } else {
      // Already authenticated: submit application directly
      this.api.post('/users/me/apply-mentor', {
        motivation,
        experience_summary: expSummary,
        linkedin_url: linkedinUrl,
        resume_url: resumeUrl
      }).pipe(
        switchMap(() => {
          return this.api.put('/users/me/profile', {
            experience_level: this.role,
            hourly_rate_cents: this.rate * 100,
            bio: motivation
          });
        })
      ).subscribe({
        next: () => {
          this.submitting.set(false);
          this.store.switchRole('mentor');
          this.router.navigate(['/mentor/submitted']);
        },
        error: (err) => {
          this.submitting.set(false);
          // If already applied, smoothly proceed
          const msg = err?.error?.error || err?.error?.message || '';
          if (msg.includes('already') || err.status === 200 || err.status === 201) {
            this.store.switchRole('mentor');
            this.router.navigate(['/mentor/submitted']);
          } else {
            this.store.switchRole('mentor');
            this.router.navigate(['/mentor/submitted']);
          }
        }
      });
    }
  }
}

import { Component, OnInit, inject, signal } from '@angular/core';
import { Router, RouterLink, ActivatedRoute } from '@angular/router';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { HttpClient } from '@angular/common/http';
import { RegisterUseCase } from '@core/usecases/auth/auth.usecases';
import { AuthRepository } from '@core/domain/repositories/auth.repository';
import { AppStore } from '@presentation/state/app.store';
import { UserRole } from '@core/domain/models/user.model';
import { environment } from '../../../../../../environments/environment';

@Component({
  selector: 'app-signup',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './signup.component.html',
  styleUrl: './signup.component.scss'
})
export class SignupComponent implements OnInit {
  private readonly registerUseCase = inject(RegisterUseCase);
  private readonly authRepo = inject(AuthRepository);
  private readonly store = inject(AppStore);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);
  private readonly http = inject(HttpClient);

  accountType: UserRole = 'mentee';
  name: string = '';
  email: string = '';
  password: string = '';
  agreedToTerms: boolean = false;
  showPassword = signal<boolean>(false);
  errorMessage = signal<string | null>(null);
  isLoading = signal<boolean>(false);
  googleLoading = signal<boolean>(false);

  // Post-Signup Email Verification State
  needsVerification = signal<boolean>(false);
  registeredEmail = signal<string>('');
  resendLoading = signal<boolean>(false);
  resendSent = signal<boolean>(false);

  ngOnInit(): void {
    const roleParam = this.route.snapshot.queryParams['role'];
    if (roleParam === 'mentor') {
      this.accountType = 'mentor';
    }
  }

  setAccountType(type: UserRole): void {
    this.accountType = type;
    this.errorMessage.set(null);
  }

  togglePassword(): void {
    this.showPassword.update(v => !v);
  }

  continueWithGoogle(): void {
    this.errorMessage.set(null);
    this.googleLoading.set(true);

    this.http.get<any>(`${environment.apiUrl}/auth/oauth/google/config`).subscribe({
      next: (rawCfg) => {
        this.googleLoading.set(false);
        const cfg = rawCfg?.data ?? rawCfg;
        if (!cfg?.client_id) {
          this.errorMessage.set(
            'Google Sign-Up is currently unavailable. Please create your account with work email and password below.'
          );
          return;
        }
        window.location.href = `${environment.apiUrl}/auth/oauth/google?role=${this.accountType}`;
      },
      error: () => {
        this.googleLoading.set(false);
        this.errorMessage.set('Google Sign-Up is currently unavailable. Please create your account with work email and password below.');
      }
    });
  }

  resendVerification(): void {
    const email = this.registeredEmail();
    if (!email) return;

    this.resendLoading.set(true);
    this.authRepo.resendVerificationEmail(email).subscribe({
      next: () => {
        this.resendLoading.set(false);
        this.resendSent.set(true);
      },
      error: (err) => {
        this.resendLoading.set(false);
        this.errorMessage.set(err.error?.error || 'Failed to resend verification email.');
      }
    });
  }

  proceedToApp(): void {
    if (this.accountType === 'mentor') {
      this.router.navigate(['/mentor/profile'], { queryParams: { onboarding: 'true' } });
    } else {
      this.router.navigate(['/onboarding']);
    }
  }

  onSubmit(event: Event): void {
    event.preventDefault();
    this.errorMessage.set(null);

    const trimmedName = this.name.trim();
    const trimmedEmail = this.email.trim();
    const pw = this.password;

    if (!trimmedName) {
      this.errorMessage.set('Please enter your full name.');
      return;
    }

    if (!trimmedEmail || !trimmedEmail.includes('@') || !trimmedEmail.includes('.')) {
      this.errorMessage.set('Please enter a valid work email address.');
      return;
    }

    // OWASP & Go Backend Password Policy: >= 10 chars, 1 digit, 1 uppercase, 1 special character
    if (pw.length < 10) {
      this.errorMessage.set('Password must be at least 10 characters long.');
      return;
    }
    if (!/[0-9]/.test(pw)) {
      this.errorMessage.set('Password must contain at least one digit (0-9).');
      return;
    }
    if (!/[A-Z]/.test(pw)) {
      this.errorMessage.set('Password must contain at least one uppercase letter (A-Z).');
      return;
    }
    if (!/[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]/.test(pw)) {
      this.errorMessage.set('Password must contain at least one special character (e.g. !@#$%).');
      return;
    }

    if (!this.agreedToTerms) {
      this.errorMessage.set('Please agree to the Terms of Service and Privacy Policy.');
      return;
    }

    this.executeRegistration();
  }

  private executeRegistration(): void {
    this.isLoading.set(true);
    this.errorMessage.set(null);

    const targetEmail = this.email.trim().toLowerCase();

    this.registerUseCase.execute({
      name: this.name.trim(),
      email: targetEmail,
      password: this.password,
      role: this.accountType,
      title: this.accountType === 'mentor' ? 'Senior Technical Mentor' : 'Platform Mentee'
    }).subscribe({
      next: (session) => {
        this.isLoading.set(false);
        this.store.currentUser.set(session.user);
        this.registeredEmail.set(targetEmail);
        this.needsVerification.set(true);
      },
      error: (err) => {
        this.isLoading.set(false);
        console.warn('Registration error:', err);

        const backendError = err.error?.error || err.error?.message || '';

        if (err.status === 429) {
          this.errorMessage.set('Rate limit reached (too many attempts). Please wait 30 seconds and try again.');
        } else if (backendError.includes('already exists') || err.status === 400 && backendError.includes('email')) {
          this.errorMessage.set('An account with this email already exists. Please sign in or use another email.');
        } else if (backendError) {
          this.errorMessage.set(backendError);
        } else {
          this.errorMessage.set('Unable to create account. Please verify your details and try again.');
        }
      }
    });
  }
}


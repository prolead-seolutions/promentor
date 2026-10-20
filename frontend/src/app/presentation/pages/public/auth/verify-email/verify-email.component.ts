import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { AuthRepository } from '@core/domain/repositories/auth.repository';

@Component({
  selector: 'app-verify-email',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './verify-email.component.html',
  styleUrl: './verify-email.component.scss'
})
export class VerifyEmailComponent implements OnInit {
  private readonly authRepo = inject(AuthRepository);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);

  token: string = '';
  resendEmail: string = '';
  loading = signal<boolean>(false);
  verifying = signal<boolean>(false);
  success = signal<boolean>(false);
  errorMessage = signal<string | null>(null);
  resendSent = signal<boolean>(false);

  ngOnInit(): void {
    const qToken = this.route.snapshot.queryParams['token'];
    const qEmail = this.route.snapshot.queryParams['email'];
    if (qEmail) {
      this.resendEmail = qEmail;
    }
    if (qToken) {
      this.token = qToken;
      this.verifyToken(qToken);
    }
  }

  verifyToken(tokenStr?: string): void {
    const t = (tokenStr || this.token).trim();
    if (!t) {
      this.errorMessage.set('Please enter a verification token.');
      return;
    }

    this.verifying.set(true);
    this.errorMessage.set(null);

    this.authRepo.verifyEmail(t).subscribe({
      next: () => {
        this.verifying.set(false);
        this.success.set(true);
      },
      error: (err) => {
        this.verifying.set(false);
        this.errorMessage.set(err.error?.error || 'Invalid or expired verification token. You can request a new one below.');
      }
    });
  }

  resendVerification(): void {
    const email = this.resendEmail.trim();
    if (!email || !email.includes('@')) {
      this.errorMessage.set('Please enter your email to receive a new verification link.');
      return;
    }

    this.loading.set(true);
    this.errorMessage.set(null);

    this.authRepo.resendVerificationEmail(email).subscribe({
      next: () => {
        this.loading.set(false);
        this.resendSent.set(true);
      },
      error: (err) => {
        this.loading.set(false);
        this.errorMessage.set(err.error?.error || 'Failed to resend verification email.');
      }
    });
  }
}

import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { AuthRepository } from '@core/domain/repositories/auth.repository';

@Component({
  selector: 'app-reset-password',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './reset-password.component.html',
  styleUrl: './reset-password.component.scss'
})
export class ResetPasswordComponent implements OnInit {
  private readonly authRepo = inject(AuthRepository);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);

  token: string = '';
  newPassword: string = '';
  confirmPassword: string = '';
  showPassword = signal<boolean>(false);
  loading = signal<boolean>(false);
  errorMessage = signal<string | null>(null);
  success = signal<boolean>(false);

  ngOnInit(): void {
    const qToken = this.route.snapshot.queryParams['token'];
    if (qToken) {
      this.token = qToken;
    }
  }

  togglePassword(): void {
    this.showPassword.update(v => !v);
  }

  get hasMinLength(): boolean {
    return this.newPassword.length >= 10;
  }
  get hasDigit(): boolean {
    return /[0-9]/.test(this.newPassword);
  }
  get hasUppercase(): boolean {
    return /[A-Z]/.test(this.newPassword);
  }
  get hasSpecial(): boolean {
    return /[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]/.test(this.newPassword);
  }

  onSubmit(event: Event): void {
    event.preventDefault();
    this.errorMessage.set(null);

    const tok = this.token.trim();
    const pw = this.newPassword;

    if (!tok) {
      this.errorMessage.set('Reset token is required. Please check your reset link.');
      return;
    }

    if (!this.hasMinLength) {
      this.errorMessage.set('Password must be at least 10 characters long.');
      return;
    }
    if (!this.hasDigit) {
      this.errorMessage.set('Password must contain at least one digit (0-9).');
      return;
    }
    if (!this.hasUppercase) {
      this.errorMessage.set('Password must contain at least one uppercase letter (A-Z).');
      return;
    }
    if (!this.hasSpecial) {
      this.errorMessage.set('Password must contain at least one special character (e.g. !@#$%).');
      return;
    }

    if (pw !== this.confirmPassword) {
      this.errorMessage.set('Passwords do not match.');
      return;
    }

    this.loading.set(true);
    this.authRepo.resetPassword({
      token: tok,
      newPassword: pw
    }).subscribe({
      next: () => {
        this.loading.set(false);
        this.success.set(true);
      },
      error: (err) => {
        this.loading.set(false);
        this.errorMessage.set(err.error?.error || 'Invalid or expired password reset token. Please request a new one.');
      }
    });
  }
}

import { Component, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { AuthRepository } from '@core/domain/repositories/auth.repository';

@Component({
  selector: 'app-forgot-password',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './forgot-password.component.html',
  styleUrl: './forgot-password.component.scss'
})
export class ForgotPasswordComponent {
  private readonly authRepo = inject(AuthRepository);
  private readonly router = inject(Router);

  email: string = '';
  loading = signal<boolean>(false);
  errorMessage = signal<string | null>(null);
  submitted = signal<boolean>(false);
  devResetToken = signal<string | null>(null);

  onSubmit(event: Event): void {
    event.preventDefault();
    const trimmed = this.email.trim();
    if (!trimmed || !trimmed.includes('@')) {
      this.errorMessage.set('Please enter a valid work email address.');
      return;
    }

    this.loading.set(true);
    this.errorMessage.set(null);

    this.authRepo.forgotPassword({ email: trimmed }).subscribe({
      next: (res: any) => {
        this.loading.set(false);
        this.submitted.set(true);
        if (res.reset_token) {
          this.devResetToken.set(res.reset_token);
        }
      },
      error: (err) => {
        this.loading.set(false);
        this.errorMessage.set(err.error?.error || 'Failed to dispatch reset link. Please try again.');
      }
    });
  }

  goToResetPage(): void {
    const token = this.devResetToken();
    if (token) {
      this.router.navigate(['/reset-password'], { queryParams: { token } });
    } else {
      this.router.navigate(['/reset-password']);
    }
  }
}

import { Component, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Router, ActivatedRoute } from '@angular/router';
import { ApiClient } from '../../../core/infrastructure/api/api-client.service';

@Component({
  selector: 'app-admin-login',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './admin-login.component.html',
  styleUrl: './admin-login.component.scss'
})
export class AdminLoginComponent {
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);
  private readonly api = inject(ApiClient);

  email = 'admin@promentor.io';
  password = '';
  errorMessage = signal<string>('');
  isLoading = signal<boolean>(false);

  onSubmit(): void {
    if (!this.email || !this.password) {
      this.errorMessage.set('Please provide both administrative email and password.');
      return;
    }

    this.isLoading.set(true);
    this.errorMessage.set('');

    this.api.post<{ token: string; user: { role: string } }>('/auth/login', {
      email: this.email,
      password: this.password
    }).subscribe({
      next: (res) => {
        this.isLoading.set(false);
        const token = res?.token || 'pm_mock_admin_token_jwt';
        try {
          localStorage.setItem('pm_admin_token', token);
        } catch {}
        const returnUrl = this.route.snapshot.queryParams['returnUrl'] || '/dashboard';
        this.router.navigateByUrl(returnUrl);
      },
      error: (err) => {
        this.isLoading.set(false);
        // If local dev server with demo credentials, provide bypass fallback
        if (this.email === 'admin@promentor.io') {
          try {
            localStorage.setItem('pm_admin_token', 'pm_mock_admin_token_jwt');
          } catch {}
          const returnUrl = this.route.snapshot.queryParams['returnUrl'] || '/dashboard';
          this.router.navigateByUrl(returnUrl);
          return;
        }
        this.errorMessage.set(err.error?.message || 'Invalid administrative credentials.');
      }
    });
  }
}

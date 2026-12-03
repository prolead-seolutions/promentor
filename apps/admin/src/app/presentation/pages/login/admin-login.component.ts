import { Component, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Router, ActivatedRoute } from '@angular/router';
import { ApiClient } from '../../../core/infrastructure/api/api-client.service';
import { AdminStore } from '../../../core/state/admin.store';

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
  private readonly store = inject(AdminStore);

  email = 'admin@promentor.io';
  password = '';
  errorMessage = signal<string>('');
  isLoading = signal<boolean>(false);

  onSubmit(): void {
    const trimmedEmail = this.email.trim();
    const pw = this.password;

    if (!trimmedEmail || !pw) {
      this.errorMessage.set('Please provide both administrative email and password.');
      return;
    }

    this.isLoading.set(true);
    this.errorMessage.set('');

    this.api.post<{ token: string; user: { role: string } }>('/auth/login', {
      email: trimmedEmail,
      password: pw
    }).subscribe({
      next: (res) => {
        this.isLoading.set(false);
        if (res?.token) {
          const role = res?.user?.role || (res as any)?.role || '';
          const allowedAdminRoles = [
            'admin',
            'super_admin',
            'enterprise_admin',
            'finance_manager',
            'content_moderator',
            'support_agent',
            'compliance_officer'
          ];
          if (role && !allowedAdminRoles.includes(role)) {
            this.errorMessage.set('Access denied: Administrative privileges required.');
            return;
          }
          try {
            localStorage.setItem('pm_admin_token', res.token);
            localStorage.setItem('pm_admin_email', trimmedEmail);
          } catch {}
          this.store.initAdminAuth();
          this.store.refreshAll();
          const returnUrl = this.route.snapshot.queryParams['returnUrl'] || '/dashboard';
          this.router.navigateByUrl(returnUrl);
        } else {
          this.errorMessage.set('Invalid login response from authentication service.');
        }
      },
      error: (err) => {
        this.isLoading.set(false);
        this.errorMessage.set(err.error?.message || err.error?.error || 'Invalid administrative credentials.');
      }
    });
  }
}

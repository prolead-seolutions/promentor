import { Component, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { AdminStore } from '../../../core/state/admin.store';

@Component({
  selector: 'app-admin-shell',
  standalone: true,
  imports: [CommonModule, RouterLink, RouterLinkActive, RouterOutlet],
  templateUrl: './admin-shell.component.html',
  styleUrl: './admin-shell.component.scss'
})
export class AdminShellComponent {
  private readonly router = inject(Router);
  readonly store = inject(AdminStore);

  readonly adminEmail = signal<string>(
    (() => {
      try {
        return localStorage.getItem('pm_admin_email') || 'afari@gmail.com';
      } catch {
        return 'afari@gmail.com';
      }
    })()
  );

  readonly theme = signal<'dark' | 'light'>(
    (() => {
      try {
        return (localStorage.getItem('pm_admin_theme') as 'dark' | 'light') || 'dark';
      } catch {
        return 'dark';
      }
    })()
  );

  readonly mobileNavOpen = signal<boolean>(false);

  toggleMobileNav(): void {
    this.mobileNavOpen.update(v => !v);
  }

  closeMobileNav(): void {
    this.mobileNavOpen.set(false);
  }

  constructor() {
    this.applyTheme(this.theme());
  }

  toggleTheme(): void {
    const next = this.theme() === 'dark' ? 'light' : 'dark';
    this.theme.set(next);
    this.applyTheme(next);
  }

  private applyTheme(t: 'dark' | 'light'): void {
    try {
      localStorage.setItem('pm_admin_theme', t);
      document.documentElement.setAttribute('data-theme', t);
      document.body.setAttribute('data-theme', t);
    } catch {}
  }

  logout(): void {
    this.store.logout();
    try {
      localStorage.removeItem('pm_admin_token');
      localStorage.removeItem('pm_admin_email');
    } catch {}
    this.router.navigate(['/login']);
  }
}


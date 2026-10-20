import { Component, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, RouterLink, RouterLinkActive, NavigationEnd } from '@angular/router';
import { filter } from 'rxjs';
import { AppStore } from '@presentation/state/app.store';
import { AuthRepository } from '@core/domain/repositories/auth.repository';
import { UserRole } from '@core/domain/models/user.model';

@Component({
  selector: 'app-mentor-shell',
  standalone: true,
  imports: [CommonModule, RouterLink, RouterLinkActive],
  templateUrl: './mentor-shell.component.html',
  styleUrl: './mentor-shell.component.scss'
})
export class MentorShellComponent {
  readonly store = inject(AppStore);
  private readonly router = inject(Router);
  private readonly authRepo = inject(AuthRepository);

  readonly isMobileNavOpen = signal<boolean>(false);
  readonly isOpenToRequests = signal<boolean>(true);
  readonly currentUrl = signal<string>(this.router.url);

  logout(): void {
    this.authRepo.logout().subscribe({
      next: () => {
        this.store.clearUser();
        this.router.navigate(['/login']);
      },
      error: () => {
        this.store.clearUser();
        this.router.navigate(['/login']);
      }
    });
  }

  constructor() {
    this.router.events.pipe(
      filter(event => event instanceof NavigationEnd)
    ).subscribe((event: any) => {
      this.currentUrl.set(event.urlAfterRedirects || event.url);
    });
  }

  toggleMobileNav(): void {
    this.isMobileNavOpen.update(v => !v);
  }

  closeMobileNav(): void {
    this.isMobileNavOpen.set(false);
  }

  toggleAvailability(): void {
    this.isOpenToRequests.update(v => !v);
  }

  readonly currentTitle = computed(() => {
    const url = this.currentUrl();
    if (url.includes('/requests')) return 'Requests';
    if (url.includes('/sessions')) return 'Sessions';
    if (url.includes('/prep')) return 'Session prep';
    if (url.includes('/availability')) return 'Availability';
    if (url.includes('/earnings')) return 'Earnings';
    if (url.includes('/mentees')) return 'Mentees';
    if (url.includes('/async-reviews')) return 'Code Teardowns';
    if (url.includes('/tasks')) return 'Action Tasks';
    if (url.includes('/masterclasses')) return 'Masterclasses';
    return 'Dashboard';
  });

  switchRole(role: UserRole): void {
    this.store.switchRole(role);
    if (role === 'mentor') {
      this.router.navigate(['/mentor/dashboard']);
    } else if (role === 'admin') {
      this.router.navigate(['/admin/dashboard']);
    } else {
      this.router.navigate(['/member/dashboard']);
    }
    this.closeMobileNav();
  }

  readonly displayName = computed(() => {
    const u = this.store.currentUser();
    return u?.name || 'Mentor';
  });

  readonly displayTitle = computed(() => {
    const u = this.store.currentUser();
    return u?.title || 'Mentor';
  });

  readonly userAvatar = computed(() => {
    const u = this.store.currentUser();
    return u?.avatarUrl || '/images/avatars/default.svg';
  });
}

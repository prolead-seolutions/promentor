import { Component, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, RouterLink, RouterLinkActive, NavigationEnd } from '@angular/router';
import { filter } from 'rxjs';
import { AppStore } from '@presentation/state/app.store';
import { AuthRepository } from '@core/domain/repositories/auth.repository';
import { UserRole } from '@core/domain/models/user.model';

@Component({
  selector: 'app-member-shell',
  standalone: true,
  imports: [CommonModule, RouterLink, RouterLinkActive],
  templateUrl: './member-shell.component.html',
  styleUrl: './member-shell.component.scss'
})
export class MemberShellComponent {
  readonly store = inject(AppStore);
  private readonly router = inject(Router);
  private readonly authRepo = inject(AuthRepository);

  readonly isMobileNavOpen = signal<boolean>(false);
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

  switchRole(role: UserRole): void {
    this.store.switchRole(role);
    if (role === 'mentor') {
      this.router.navigate(['/mentor/dashboard']);
    } else {
      this.router.navigate(['/member/dashboard']);
    }
    this.closeMobileNav();
  }

  readonly currentTitle = computed(() => {
    const url = this.currentUrl();
    if (url.includes('/mentor/') || url.includes('/mentors/') || url.includes('/mentor-profile')) return 'Mentor Profile';
    if (url.includes('/discovery')) return 'Find a mentor';
    if (url.includes('/ai-match')) return 'AI Match Reasoning';
    if (url.includes('/sessions')) return 'Sessions';
    if (url.includes('/coach')) return 'Coach';
    if (url.includes('/roadmap')) return 'Roadmap';
    if (url.includes('/learning')) return 'Learning';
    if (url.includes('/async-reviews')) return 'Code Reviews';
    if (url.includes('/tasks')) return 'Action Tasks';
    if (url.includes('/messages')) return 'Messages';
    if (url.includes('/billing')) return 'Billing';
    if (url.includes('/profile')) return 'Profile';
    return 'Today';
  });

  readonly displayName = computed(() => {
    const u = this.store.currentUser();
    return u?.name || 'Member';
  });

  readonly displayTitle = computed(() => {
    const u = this.store.currentUser();
    return u?.title || 'Member';
  });

  readonly userAvatar = computed(() => {
    const u = this.store.currentUser();
    return u?.avatarUrl || '/images/avatars/default.svg';
  });
}

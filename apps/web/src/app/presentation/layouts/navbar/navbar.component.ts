import { Component, HostListener, inject, signal, computed, OnInit } from '@angular/core';
import { Router, RouterLink, RouterLinkActive } from '@angular/router';
import { CommonModule } from '@angular/common';
import { AppStore } from '../../state/app.store';
import { AuthRepository } from '../../../core/domain/repositories/auth.repository';
import { CmsService } from '../../../core/infrastructure/services/cms.service';

@Component({
  selector: 'app-navbar',
  standalone: true,
  imports: [CommonModule, RouterLink, RouterLinkActive],
  templateUrl: './navbar.component.html',
  styleUrl: './navbar.component.scss'
})
export class NavbarComponent implements OnInit {
  readonly store = inject(AppStore);
  private readonly router = inject(Router);
  private readonly authRepo = inject(AuthRepository);
  private readonly cms = inject(CmsService);

  readonly isScrolled = signal<boolean>(false);
  readonly announcementDismissed = signal<boolean>(false);
  readonly mobileMenuOpen = signal<boolean>(false);
  readonly announcementVisible = signal<boolean>(true);
  readonly announcementText = signal<string>(
    'Accelerate your career — 1:1 engineering mentorship with Staff+ leaders from Netflix, Google & Stripe.'
  );
  readonly announcementLink = signal<string>('/mentors');
  readonly announcementCta = signal<string>('Explore mentors');

  ngOnInit(): void {
    this.cms.getSections('site-info').subscribe({
      next: (data) => {
        if (!data || Object.keys(data).length === 0) return;
        const annc = data['announcement'];
        if (!annc || annc.is_active === false) {
          this.announcementVisible.set(false);
          return;
        }
        const parsed = this.cms.parseJson<{
          is_enabled?: boolean;
          banner_text?: string;
          banner_link?: string;
          cta_text?: string;
        }>(annc.content_json, {});
        if (parsed.is_enabled === false) {
          this.announcementVisible.set(false);
          return;
        }
        this.announcementVisible.set(true);
        if (parsed.banner_text) this.announcementText.set(parsed.banner_text);
        if (parsed.banner_link) this.announcementLink.set(parsed.banner_link);
        if (parsed.cta_text) this.announcementCta.set(parsed.cta_text);
      }
    });
  }

  readonly isAuthenticated = computed<boolean>(() => {
    return this.store.isAuthenticated();
  });

  readonly currentRole = computed<string>(() => {
    return this.store.currentRole();
  });

  readonly dashboardLink = computed<string>(() => {
    if (this.currentRole() === 'mentor') {
      const u = this.store.currentUser();
      if (!u.isMentorApproved) {
        const isComplete = u.profileComplete || (
          u.name && u.name !== 'Platform Member' && u.name !== 'Platform Mentee' && u.title && u.title !== 'Engineering Member' && u.title !== 'Engineering Mentee'
        );
        if (!isComplete) return '/mentor/profile';
        if (u.applicationStatus === 'none' && !u.hasMentorApplication) return '/mentor/apply';
        return '/mentor/submitted';
      }
      return '/mentor/dashboard';
    }
    return '/mentee/dashboard';
  });

  readonly dashboardLabel = computed<string>(() => {
    if (this.currentRole() === 'mentor') {
      const u = this.store.currentUser();
      if (!u.isMentorApproved) {
        const isComplete = u.profileComplete || (
          u.name && u.name !== 'Platform Member' && u.name !== 'Platform Mentee' && u.title && u.title !== 'Engineering Member' && u.title !== 'Engineering Mentee'
        );
        if (!isComplete) return 'Setup Profile';
        if (u.applicationStatus === 'none' && !u.hasMentorApplication) return 'Apply as Mentor';
        return 'Review Status';
      }
      return 'Mentor Studio';
    }
    return 'Dashboard';
  });

  readonly displayName = computed<string>(() => {
    const u = this.store.currentUser();
    return u?.name || 'Account';
  });

  readonly userAvatar = computed<string>(() => {
    const u = this.store.currentUser();
    return u?.avatarUrl || '/images/avatars/default.svg';
  });

  @HostListener('window:scroll')
  onWindowScroll(): void {
    if (typeof window !== 'undefined') {
      this.isScrolled.set(window.scrollY > 10);
    }
  }

  toggleMobileMenu(): void {
    this.mobileMenuOpen.update(v => !v);
  }

  closeMobileMenu(): void {
    this.mobileMenuOpen.set(false);
  }

  dismissAnnouncement(): void {
    this.announcementDismissed.set(true);
  }

  logout(): void {
    this.authRepo.logout().subscribe({
      next: () => {
        this.store.clearUser();
        this.closeMobileMenu();
        this.router.navigate(['/']);
      },
      error: () => {
        this.store.clearUser();
        this.closeMobileMenu();
        this.router.navigate(['/']);
      }
    });
  }
}

import { Component, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { NavigationEnd, Router, RouterOutlet } from '@angular/router';
import { filter } from 'rxjs/operators';
import { NavbarComponent } from './presentation/layouts/navbar/navbar.component';
import { FooterComponent } from './presentation/layouts/footer/footer.component';
import { MemberShellComponent } from './presentation/layouts/member-shell/member-shell.component';
import { MentorShellComponent } from './presentation/layouts/mentor-shell/mentor-shell.component';
import { AppStore } from './presentation/state/app.store';
import { SeoConfig, SeoService } from './core/infrastructure/services/seo.service';
import { PwaBannerComponent } from './presentation/components/pwa-banner/pwa-banner.component';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [
    CommonModule,
    RouterOutlet,
    NavbarComponent,
    FooterComponent,
    MemberShellComponent,
    MentorShellComponent,
    PwaBannerComponent
  ],
  templateUrl: './app.html',
  styleUrl: './app.scss'
})
export class App {
  private readonly router = inject(Router);
  readonly store = inject(AppStore);
  private readonly seo = inject(SeoService);

  readonly currentUrl = signal<string>(this.router.url);
  readonly routeActivated = signal<boolean>(false);

  onRouteActivate(): void {
    this.routeActivated.set(true);
  }

  private readonly seoMap: Record<string, SeoConfig> = {
    '/': {
      title: 'ProMentor — Mentorship & Masterclasses From Proven Leaders',
      description: 'Connect with verified leaders and masterclasses to grow your career with proven guidance.',
      canonicalUrl: 'https://getpromentor.com/'
    },
    '/mentors': {
      title: 'Verified Mentors — Find Your Executive Guide',
      description: 'Browse top verified mentors across software engineering, AI, leadership, and product architecture.',
      canonicalUrl: 'https://getpromentor.com/mentors'
    },
    '/pricing': {
      title: 'Transparent Pricing — Zero Subscription Traps',
      description: 'Pay per session or purchase masterclasses for lifetime access. No lock-ins or recurring fees.',
      canonicalUrl: 'https://getpromentor.com/pricing'
    },
    '/how-it-works': {
      title: 'How It Works — Curation & High-Impact Guidance',
      description: 'Learn how our verified mentor matching and live video workspace accelerates your professional journey.',
      canonicalUrl: 'https://getpromentor.com/how-it-works'
    },
    '/masterclasses': {
      title: 'Expert Masterclasses — Learn From Proven Tech Leaders',
      description: 'High-signal, operator-led masterclasses designed to master complex engineering and leadership topics.',
      canonicalUrl: 'https://getpromentor.com/masterclasses'
    },
    '/login': {
      title: 'Sign In to Your Account',
      description: 'Access your ProMentor dashboard, scheduled sessions, and learning roadmaps.',
      canonicalUrl: 'https://getpromentor.com/login'
    },
    '/signup': {
      title: 'Join ProMentor — Accelerate Your Career',
      description: 'Create your ProMentor account to connect with industry-leading mentors today.',
      canonicalUrl: 'https://getpromentor.com/signup'
    },
    '/mentor/welcome': {
      title: 'Become a Mentor — Share Your Expertise',
      description: 'Host 1:1 sessions, subscription plans, live classes, and certification programmes on ProMentor.',
      canonicalUrl: 'https://getpromentor.com/mentor/welcome'
    },
    '/mentor/apply': {
      title: 'Apply to Become a Mentor',
      description: 'Share your hard-won expertise with ambitious builders. Join an elite collective of verified leaders.',
      canonicalUrl: 'https://getpromentor.com/mentor/apply'
    },
    '/forgot-password': {
      title: 'Forgot Password',
      description: 'Request a secure password reset link for your ProMentor account.',
      canonicalUrl: 'https://getpromentor.com/forgot-password'
    },
    '/reset-password': {
      title: 'Reset Password',
      description: 'Choose a new password for your ProMentor account.',
      canonicalUrl: 'https://getpromentor.com/reset-password'
    },
    '/terms': {
      title: 'Terms of Service — ProMentor',
      description: 'Read ProMentor Terms of Service, transaction split terms, and cancellation policy.',
      canonicalUrl: 'https://getpromentor.com/terms'
    },
    '/terms-of-service': {
      title: 'Terms of Service — ProMentor',
      description: 'Read ProMentor Terms of Service, transaction split terms, and cancellation policy.',
      canonicalUrl: 'https://getpromentor.com/terms'
    },
    '/privacy': {
      title: 'Privacy Policy — ProMentor',
      description: 'Learn how ProMentor collects, protects, and manages your personal data.',
      canonicalUrl: 'https://getpromentor.com/privacy'
    },
    '/privacy-policy': {
      title: 'Privacy Policy — ProMentor',
      description: 'Learn how ProMentor collects, protects, and manages your personal data.',
      canonicalUrl: 'https://getpromentor.com/privacy'
    }
  };

  constructor() {
    this.router.events
      .pipe(filter((event): event is NavigationEnd => event instanceof NavigationEnd))
      .subscribe((event: NavigationEnd) => {
        const destUrl = event.urlAfterRedirects || event.url;
        this.currentUrl.set(destUrl);
        this.updatePageSeo(destUrl);
      });
  }

  private updatePageSeo(url: string): void {
    const cleanPath = url.split('?')[0].split('#')[0] || '/';
    if (this.seoMap[cleanPath]) {
      this.seo.updateTags(this.seoMap[cleanPath]);
    } else if (cleanPath.startsWith('/mentee') || cleanPath.startsWith('/member')) {
      this.seo.updateTags({
        title: 'Mentee Portal',
        description: 'Manage your mentorship sessions, goals, and direct conversations.',
        canonicalUrl: `https://getpromentor.com${cleanPath}`
      });
    } else if (cleanPath.startsWith('/mentor')) {
      this.seo.updateTags({
        title: 'Mentor Studio',
        description: 'Manage your mentorship availability, bookings, and mentee roadmap guidance.',
        canonicalUrl: `https://getpromentor.com${cleanPath}`
      });
    }
  }

  readonly currentPortal = computed<'public' | 'mentee' | 'mentor' | 'session-room'>(() => {
    const url = this.currentUrl();
    const userRole = this.store.currentUser()?.role;

    // Full-screen dedicated immersive layout for live session room
    if (url.includes('/session-room')) {
      return 'session-room';
    }

    // Mentor portal routes
    if (
      (url.startsWith('/mentor/') || url === '/mentor') &&
      !url.startsWith('/mentor/welcome') &&
      !url.startsWith('/mentor/apply') &&
      !url.startsWith('/mentor/submitted')
    ) {
      return 'mentor';
    }

    // Preserve Mentor Studio when mentor visits messages
    if (userRole === 'mentor' && (
      url.startsWith('/mentee/messages') || url.startsWith('/member/messages')
    )) {
      return 'mentor';
    }

    if (
      url.startsWith('/mentee/') ||
      url === '/mentee' ||
      url.startsWith('/member/') ||
      url === '/member' ||
      url.startsWith('/masterclasses/player')
    ) {
      return 'mentee';
    }
    return 'public';
  });

  readonly isAuthOrOnboarding = computed<boolean>(() => {
    const url = this.currentUrl();
    return (
      url === '/login' ||
      url.startsWith('/login?') ||
      url === '/signup' ||
      url.startsWith('/signup?') ||
      url.startsWith('/forgot-password') ||
      url.startsWith('/reset-password') ||
      url.startsWith('/verify-email') ||
      url.startsWith('/onboarding') ||
      url.startsWith('/mentor/apply') ||
      url.startsWith('/mentor/submitted')
    );
  });
}

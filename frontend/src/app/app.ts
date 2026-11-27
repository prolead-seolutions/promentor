import { Component, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { NavigationEnd, Router, RouterOutlet } from '@angular/router';
import { filter } from 'rxjs/operators';
import { NavbarComponent } from './presentation/layouts/navbar/navbar.component';
import { FooterComponent } from './presentation/layouts/footer/footer.component';
import { MemberShellComponent } from './presentation/layouts/member-shell/member-shell.component';
import { MentorShellComponent } from './presentation/layouts/mentor-shell/mentor-shell.component';
import { AppStore } from './presentation/state/app.store';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [
    CommonModule,
    RouterOutlet,
    NavbarComponent,
    FooterComponent,
    MemberShellComponent,
    MentorShellComponent
  ],
  templateUrl: './app.html',
  styleUrl: './app.scss'
})
export class App {
  private readonly router = inject(Router);
  readonly store = inject(AppStore);

  readonly currentUrl = signal<string>(this.router.url);

  constructor() {
    this.router.events
      .pipe(filter((event): event is NavigationEnd => event instanceof NavigationEnd))
      .subscribe((event: NavigationEnd) => {
        this.currentUrl.set(event.urlAfterRedirects || event.url);
      });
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

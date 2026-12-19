import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, RouterLink, RouterLinkActive, NavigationEnd } from '@angular/router';
import { filter } from 'rxjs';
import { AppStore } from '@presentation/state/app.store';
import { AuthRepository } from '@core/domain/repositories/auth.repository';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { CommunicationRepository } from '@core/domain/repositories/communication.repository';
import { UserRole } from '@core/domain/models/user.model';
import { CoachStatusService } from '@core/infrastructure/services/coach-status.service';

@Component({
  selector: 'app-member-shell',
  standalone: true,
  imports: [CommonModule, RouterLink, RouterLinkActive],
  templateUrl: './member-shell.component.html',
  styleUrl: './member-shell.component.scss'
})
export class MemberShellComponent implements OnInit {
  readonly store = inject(AppStore);
  readonly coachStatus = inject(CoachStatusService);
  private readonly router = inject(Router);
  private readonly authRepo = inject(AuthRepository);
  private readonly sessionRepo = inject(SessionRepository);
  private readonly commsRepo = inject(CommunicationRepository);

  readonly isMobileNavOpen = signal<boolean>(false);
  readonly currentUrl = signal<string>(this.router.url);

  readonly upcomingSessionsCount = signal<number>(0);
  readonly unreadMessagesCount = signal<number>(0);

  constructor() {
    this.router.events.pipe(
      filter(event => event instanceof NavigationEnd)
    ).subscribe((event: any) => {
      const nextUrl = event.urlAfterRedirects || event.url;
      this.currentUrl.set(nextUrl);
      if (nextUrl.includes('/messages')) {
        this.unreadMessagesCount.set(0);
      } else {
        this.refreshSidebarCounts();
      }
    });
  }

  readonly isAdmin = computed(() => {
    const u = this.store.currentUser() as any;
    const role = (u?.role || '').toLowerCase();
    return role === 'admin' || role === 'super_admin' || u?.isAdmin === true;
  });

  ngOnInit(): void {
    this.coachStatus.load();
    this.refreshSidebarCounts();
  }

  refreshSidebarCounts(): void {
    this.sessionRepo.getSessions(undefined, 'mentee').subscribe({
      next: (sessions) => {
        const list = sessions || [];
        this.upcomingSessionsCount.set(list.filter(s => s.status === 'scheduled').length);

        if (this.currentUrl().includes('/messages')) {
          this.unreadMessagesCount.set(0);
          return;
        }

        const currentUserId = this.store.currentUser().id;
        const peerIds = Array.from(new Set(list.map(s => s.mentorId).filter((id): id is string => !!id)));
        if (peerIds.length === 0) {
          this.unreadMessagesCount.set(0);
          return;
        }

        let unreadTotal = 0;
        let completed = 0;
        for (const peerId of peerIds) {
          this.commsRepo.getHistory(peerId).subscribe({
            next: (msgs) => {
              unreadTotal += (msgs || []).filter(m => !m.isRead && m.senderId !== currentUserId).length;
              completed++;
              if (completed === peerIds.length) {
                this.unreadMessagesCount.set(unreadTotal);
              }
            },
            error: () => {
              completed++;
              if (completed === peerIds.length) {
                this.unreadMessagesCount.set(unreadTotal);
              }
            }
          });
        }
      },
      error: () => {}
    });
  }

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
      this.router.navigate(['/mentee/dashboard']);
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
    if (url.includes('/discussions')) return 'Discussions';
    if (url.includes('/async-reviews')) return 'Code Reviews';
    if (url.includes('/tasks')) return 'Action Tasks';
    if (url.includes('/messages')) return 'Messages';
    if (url.includes('/billing')) return 'Billing';
    if (url.includes('/profile')) return 'Profile';
    return 'Today';
  });

  readonly displayName = computed(() => {
    const u = this.store.currentUser();
    return u?.name || 'Mentee';
  });

  readonly displayTitle = computed(() => {
    const u = this.store.currentUser();
    return u?.title || 'Mentee';
  });

  readonly userAvatar = computed(() => {
    const u = this.store.currentUser();
    return u?.avatarUrl || '/images/avatars/default.svg';
  });
}

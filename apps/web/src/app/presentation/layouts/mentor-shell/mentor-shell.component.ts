import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, RouterLink, RouterLinkActive, NavigationEnd } from '@angular/router';
import { filter } from 'rxjs';
import { AppStore } from '@presentation/state/app.store';
import { AuthRepository } from '@core/domain/repositories/auth.repository';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { CommunicationRepository } from '@core/domain/repositories/communication.repository';
import { ApiClient } from '@core/infrastructure/api/api-client.service';
import { UserRole } from '@core/domain/models/user.model';

@Component({
  selector: 'app-mentor-shell',
  standalone: true,
  imports: [CommonModule, RouterLink, RouterLinkActive],
  templateUrl: './mentor-shell.component.html',
  styleUrl: './mentor-shell.component.scss'
})
export class MentorShellComponent implements OnInit {
  readonly store = inject(AppStore);
  private readonly router = inject(Router);
  private readonly authRepo = inject(AuthRepository);
  private readonly sessionRepo = inject(SessionRepository);
  private readonly commsRepo = inject(CommunicationRepository);
  private readonly api = inject(ApiClient);

  readonly isMobileNavOpen = signal<boolean>(false);
  readonly isOpenToRequests = signal<boolean>(true);
  readonly currentUrl = signal<string>(this.router.url);

  readonly pendingRequestsCount = signal<number>(0);
  readonly upcomingSessionsCount = signal<number>(0);
  readonly unreadMessagesCount = signal<number>(0);

  readonly isApproved = computed(() => !!this.store.currentUser().isMentorApproved || this.store.currentUser().applicationStatus === 'approved');
  readonly hasSubmittedApplication = computed(() => {
    const u = this.store.currentUser();
    return !!u.hasMentorApplication || (!!u.applicationStatus && u.applicationStatus !== 'none');
  });
  readonly isAdmin = computed(() => {
    const role = this.store.currentUser().role;
    return role === 'admin' || role === 'super_admin' || role === 'enterprise_admin';
  });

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

  ngOnInit(): void {
    this.refreshSidebarCounts();
    this.api.get<any>('/users/me/profile').subscribe({
      next: (res) => {
        const prof = res?.data ?? res;
        if (prof?.is_accepting_mentees !== undefined) {
          this.isOpenToRequests.set(prof.is_accepting_mentees);
        }
      },
      error: () => {}
    });
  }

  refreshSidebarCounts(): void {
    this.sessionRepo.getSessions(undefined, 'mentor').subscribe({
      next: (sessions) => {
        const list = sessions || [];
        this.pendingRequestsCount.set(list.filter(s => s.status === 'pending').length);
        this.upcomingSessionsCount.set(list.filter(s => s.status === 'scheduled').length);

        if (this.currentUrl().includes('/messages')) {
          this.unreadMessagesCount.set(0);
          return;
        }

        const currentUserId = this.store.currentUser().id;
        const peerIds = Array.from(new Set(list.map(s => s.menteeId).filter((id): id is string => !!id)));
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

  toggleAvailability(): void {
    const nextVal = !this.isOpenToRequests();
    this.isOpenToRequests.set(nextVal);
    this.api.patch('/users/me/settings', { is_accepting_mentees: nextVal }).subscribe({
      error: () => {
        this.api.put('/users/me/profile', { is_accepting_mentees: nextVal }).subscribe({
          error: () => {}
        });
      }
    });
  }

  readonly currentTitle = computed(() => {
    const url = this.currentUrl();
    if (url.includes('/profile')) return 'Profile Setup';
    if (url.includes('/requests')) return 'Requests';
    if (url.includes('/messages')) return 'Messages';
    if (url.includes('/sessions')) return 'Sessions';
    if (url.includes('/prep')) return 'Session prep';
    if (url.includes('/availability')) return 'Availability';
    if (url.includes('/earnings')) return 'Earnings';
    if (url.includes('/mentees')) return 'Mentees';
    if (url.includes('/async-reviews')) return 'Code Teardowns';
    if (url.includes('/tasks')) return 'Action Tasks';
    if (url.includes('/masterclasses')) return 'Masterclasses';
    if (url.includes('/discussions')) return 'Discussions';
    return 'Dashboard';
  });

  switchRole(role: UserRole): void {
    this.store.switchRole(role);
    if (role === 'mentor') {
      this.router.navigate(['/mentor/dashboard']);
    } else if (role === 'admin') {
      this.router.navigate(['/mentee/dashboard']);
    } else {
      this.router.navigate(['/mentee/dashboard']);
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

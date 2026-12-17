import { Injectable, computed, signal, inject } from '@angular/core';
import { User, UserRole } from '../../core/domain/models/user.model';
import { Mentor } from '../../core/domain/models/mentor.model';
import { MentorshipSession } from '../../core/domain/models/session.model';
import { Masterclass } from '../../core/domain/models/masterclass.model';
import { AppNotification } from '../../core/domain/models/goal.model';
import { SwitchRoleUseCase, GetCurrentUserUseCase } from '../../core/usecases/auth/auth.usecases';
import { NotificationRepository } from '../../core/domain/repositories/notification.repository';
import { UserRepository } from '../../core/domain/repositories/user.repository';
import { TokenSessionService } from '../../core/infrastructure/auth/token-session.service';

export type AppDomain = 'public' | 'mentee' | 'mentor' | 'masterclasses';

const INITIAL_USER: User = {
  id: '',
  name: 'Platform Mentee',
  email: '',
  role: 'mentee',
  title: 'Engineering Mentee',
  company: 'ProMentor',
  avatarUrl: '/images/avatars/default.svg',
  goals: [],
  joinedAt: '2026-10-18'
};

const INITIAL_NOTIFICATIONS: AppNotification[] = [];

export interface BookingIntent {
  mentorId: string;
  mentorName: string;
  topic: string;
  outcome?: string;
  durationMinutes: number;
  date: string;
  time: string;
  price: number;
}

@Injectable({ providedIn: 'root' })
export class AppStore {
  private readonly switchRoleUseCase = inject(SwitchRoleUseCase);
  private readonly getCurrentUserUseCase = inject(GetCurrentUserUseCase);
  private readonly notifRepo = inject(NotificationRepository);
  private readonly userRepo = inject(UserRepository);
  private readonly tokenSession = inject(TokenSessionService);

  // Core Signals
  readonly isAuthenticated = computed<boolean>(() => this.tokenSession.isAuthenticated());
  readonly currentUser = signal<User>(this.tokenSession.user() || INITIAL_USER);
  readonly currentRole = computed<UserRole>(() => this.currentUser().role);
  readonly notifications = signal<AppNotification[]>(INITIAL_NOTIFICATIONS);
  readonly unreadCount = computed(() => this.notifications().filter(n => !n.read).length);

  // Selected Entities for interactive flows
  readonly selectedMentor = signal<Mentor | null>(null);
  readonly activeSession = signal<MentorshipSession | null>(null);
  readonly selectedMasterclass = signal<Masterclass | null>(null);
  readonly bookingIntent = signal<BookingIntent | null>(null);
  readonly confirmedSession = signal<MentorshipSession | null>(null);

  // UI Drawer & Modal State
  readonly mobileMenuOpen = signal<boolean>(false);
  readonly roleSelectorOpen = signal<boolean>(false);

  constructor() {
    this.getCurrentUserUseCase.execute().subscribe(user => {
      if (user) {
        this.currentUser.set(user);
      }
    });

    if (!this.tokenSession.isAuthenticated()) {
      return;
    }

    this.userRepo.getMe().subscribe({
      next: (liveUser) => {
        if (liveUser && liveUser.id) {
          this.currentUser.set(liveUser);
          this.tokenSession.setUser(liveUser);
        }
      },
      error: () => {}
    });

    this.notifRepo.getNotifications().subscribe({
      next: (items) => {
        if (items && items.length > 0) {
          this.notifications.set(items.map(item => ({
            id: item.id,
            title: item.title,
            message: item.message,
            timeAgo: item.createdAt ? new Date(item.createdAt).toLocaleDateString([], { month: 'short', day: 'numeric' }) : 'Recently',
            read: item.isRead,
            type: item.type === 'session' ? 'session' : 'system'
          })));
        }
      },
      error: () => {}
    });
  }

  switchRole(role: UserRole): void {
    this.switchRoleUseCase.execute(role).subscribe(user => {
      this.currentUser.set(user);
    });
  }

  clearUser(): void {
    this.currentUser.set(INITIAL_USER);
  }

  markAllNotificationsRead(): void {
    this.notifRepo.markAllAsRead().subscribe();
    this.notifications.update(list => list.map(n => ({ ...n, read: true })));
  }

  toggleMobileMenu(): void {
    this.mobileMenuOpen.update(v => !v);
  }

  closeMobileMenu(): void {
    this.mobileMenuOpen.set(false);
  }
}

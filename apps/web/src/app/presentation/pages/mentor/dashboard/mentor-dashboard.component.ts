import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { Router, RouterLink } from '@angular/router';
import { CommonModule } from '@angular/common';
import { AppStore } from '@presentation/state/app.store';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { PaymentRepository } from '@core/domain/repositories/payment.repository';
import { UserRepository } from '@core/domain/repositories/user.repository';
import { ApiClient } from '@core/infrastructure/api/api-client.service';
import { getTimeGreeting, formatMoney } from '@core/utils/formatters';
import { MentorshipSession } from '@core/domain/models/session.model';
import { MentorEarnings } from '@core/domain/models/payment.model';

export interface DashboardMenteeItem {
  id: string;
  name: string;
  avatar: string;
  topic: string;
  sessionCount: number;
}

@Component({
  selector: 'app-mentor-dashboard',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './mentor-dashboard.component.html',
  styleUrl: './mentor-dashboard.component.scss'
})
export class MentorDashboardComponent implements OnInit {
  private readonly router = inject(Router);
  private readonly store = inject(AppStore);
  private readonly sessionRepo = inject(SessionRepository);
  private readonly paymentRepo = inject(PaymentRepository);
  private readonly userRepo = inject(UserRepository);
  private readonly api = inject(ApiClient);

  readonly profile = toSignal(this.userRepo.getProfile());

  readonly loading = signal<boolean>(true);
  readonly allSessions = signal<MentorshipSession[]>([]);
  readonly earnings = signal<MentorEarnings | null>(null);
  readonly openToRequests = signal<boolean>(true);
  readonly purpleBadge = signal<{ status: string; active: boolean; fee_cents: number; expires_at?: string } | null>(null);

  readonly mentorId = computed(() => this.store.currentUser().id);

  readonly greetingTime = computed(() => {
    return getTimeGreeting(this.profile()?.timezone);
  });

  readonly mentorName = computed(() => {
    const name = this.store.currentUser().name;
    return name && name !== 'Platform Member' && name !== 'Platform Mentee' ? name.split(' ')[0] : 'Mentor';
  });

  readonly pendingRequests = computed(() => {
    return this.allSessions().filter(s => s.status === 'pending');
  });

  readonly todaySessions = computed(() => {
    const today = new Date().toISOString().split('T')[0];
    return this.allSessions().filter(s => s.status === 'scheduled' && (s.date === today || s.scheduledAt?.startsWith(today)));
  });

  readonly upcomingSessions = computed(() => {
    return this.allSessions().filter(s => s.status === 'scheduled');
  });

  readonly completedCount = computed(() => {
    return this.allSessions().filter(s => s.status === 'completed').length;
  });

  readonly avgResponseTime = computed(() => {
    return this.completedCount() > 0 ? '< 2h' : 'Active SLA';
  });

  readonly thisMonthEarnings = computed(() => {
    const e = this.earnings();
    if (e && e.lifetimeEarningsCents > 0) {
      return formatMoney(e.lifetimeEarningsCents, { isBalance: true, isCents: true });
    }
    const sumCents = this.allSessions()
      .filter(s => s.status === 'completed')
      .reduce((acc, s) => acc + (s.priceCents || 0), 0);
    return formatMoney(sumCents, { isBalance: true, isCents: true });
  });

  readonly activeMentees = computed<DashboardMenteeItem[]>(() => {
    const map = new Map<string, DashboardMenteeItem>();
    for (const s of this.allSessions()) {
      const key = s.menteeId || s.menteeName || '';
      if (!key) continue;
      if (!map.has(key)) {
        map.set(key, {
          id: s.menteeId || 'mentee_' + Math.random().toString(36).substring(7),
          name: s.menteeName || 'Mentee',
          avatar: s.menteeAvatar || '/images/avatars/default.svg',
          topic: s.topic || 'Mentorship Focus',
          sessionCount: 1
        });
      } else {
        map.get(key)!.sessionCount++;
      }
    }
    return Array.from(map.values()).slice(0, 5);
  });

  ngOnInit(): void {
    this.loadDashboardData();
  }

  loadDashboardData(): void {
    this.loading.set(true);

    this.api.get<any>('/users/me/purple-badge').subscribe({
      next: (res) => this.purpleBadge.set(res),
      error: () => {}
    });

    // 1. Fetch live sessions for mentor from Go database
    this.sessionRepo.getSessions(undefined, 'mentor').subscribe({
      next: (sessions) => {
        this.allSessions.set(sessions || []);
        this.loading.set(false);
      },
      error: (err) => {
        console.warn('Could not load mentor sessions:', err);
        this.allSessions.set([]);
        this.loading.set(false);
      }
    });

    // 2. Fetch live earnings & balance from Go backend
    this.paymentRepo.getMentorEarnings().subscribe({
      next: (data) => this.earnings.set(data),
      error: () => this.earnings.set(null)
    });

    // 3. Fetch profile settings for availability toggle
    this.api.get<any>('/users/me/profile').subscribe({
      next: (res) => {
        const prof = res?.data ?? res;
        if (prof?.is_accepting_mentees !== undefined) {
          this.openToRequests.set(prof.is_accepting_mentees);
        }
      },
      error: () => {}
    });
  }

  toggleAvailability(): void {
    const newVal = !this.openToRequests();
    this.openToRequests.set(newVal);

    this.api.patch('/users/me/settings', { is_accepting_mentees: newVal }).subscribe({
      error: () => {
        this.api.put('/users/me/profile', { is_accepting_mentees: newVal }).subscribe({
          error: (err) => console.warn('Could not update availability:', err)
        });
      }
    });
  }

  onReviewRequest(id: string): void {
    this.router.navigate(['/mentor/requests', id]);
  }
}

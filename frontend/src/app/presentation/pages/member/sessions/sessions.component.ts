import { Component, computed, signal, inject, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { MentorshipSession } from '@core/domain/models/session.model';

export type SessionTab = 'upcoming' | 'pending' | 'past' | 'cancelled';

@Component({
  selector: 'app-sessions',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './sessions.component.html',
  styleUrl: './sessions.component.scss'
})
export class SessionsComponent implements OnInit {
  private readonly sessionRepo = inject(SessionRepository);

  readonly allSessions = signal<MentorshipSession[]>([]);
  readonly activeTab = signal<SessionTab>('upcoming');

  readonly upcomingCount = computed(() =>
    this.allSessions().filter(s => s.status === 'scheduled' || s.status === 'confirmed').length
  );

  readonly pendingCount = computed(() =>
    this.allSessions().filter(s => s.status === 'pending').length
  );

  readonly pastCount = computed(() =>
    this.allSessions().filter(s => s.status === 'completed').length
  );

  readonly cancelledCount = computed(() =>
    this.allSessions().filter(s => s.status === 'cancelled').length
  );

  readonly filteredSessions = computed(() => {
    const tab = this.activeTab();
    const list = this.allSessions();
    if (tab === 'upcoming') {
      return list.filter(s => s.status === 'scheduled' || s.status === 'confirmed');
    }
    if (tab === 'pending') {
      return list.filter(s => s.status === 'pending');
    }
    if (tab === 'past') {
      return list.filter(s => s.status === 'completed');
    }
    return list.filter(s => s.status === 'cancelled');
  });

  ngOnInit(): void {
    this.loadSessions();
  }

  loadSessions(): void {
    this.sessionRepo.getSessions().subscribe({
      next: (sessions) => {
        this.allSessions.set(sessions || []);
      },
      error: () => {
        this.allSessions.set([]);
      }
    });
  }

  setTab(tab: SessionTab): void {
    this.activeTab.set(tab);
  }

  getDay(s: MentorshipSession): string {
    const d = s.scheduledAt ? new Date(s.scheduledAt) : (s.date ? new Date(s.date) : null);
    if (!d || isNaN(d.getTime())) return '12';
    return d.getDate().toString().padStart(2, '0');
  }

  getMonth(s: MentorshipSession): string {
    const d = s.scheduledAt ? new Date(s.scheduledAt) : (s.date ? new Date(s.date) : null);
    if (!d || isNaN(d.getTime())) return 'OCT';
    return d.toLocaleDateString('en-US', { month: 'short' }).toUpperCase();
  }

  getSubtitle(s: MentorshipSession): string {
    const timeStr = s.time || (s.scheduledAt ? new Date(s.scheduledAt).toLocaleTimeString('en-US', { hour: 'numeric', minute: '2-digit' }) : '2:00 PM');
    const dur = s.durationMinutes || 45;
    const priceStr = s.price ? ` · $${s.price}` : '';
    return `${timeStr} (${dur}m)${priceStr}`;
  }

  getPillClass(s: MentorshipSession): string {
    if (s.status === 'confirmed' || s.status === 'scheduled') return 'pill-ok';
    if (s.status === 'pending') return 'pill-blue';
    if (s.status === 'completed') return 'pill-ok';
    return 'pill-bad';
  }

  getPillLabel(s: MentorshipSession): string {
    if (s.status === 'confirmed' || s.status === 'scheduled') return 'Confirmed';
    if (s.status === 'pending') return 'Proposed';
    if (s.status === 'completed') return 'Completed';
    return 'Cancelled';
  }

  confirmSession(s: MentorshipSession): void {
    this.sessionRepo.updateSessionStatus(s.id, 'confirmed').subscribe({
      next: () => {
        this.allSessions.update(list =>
          list.map(item => item.id === s.id ? { ...item, status: 'confirmed' } : item)
        );
      }
    });
  }

  cancelSession(s: MentorshipSession): void {
    this.sessionRepo.updateSessionStatus(s.id, 'cancelled').subscribe({
      next: () => {
        this.allSessions.update(list =>
          list.map(item => item.id === s.id ? { ...item, status: 'cancelled' } : item)
        );
      }
    });
  }
}

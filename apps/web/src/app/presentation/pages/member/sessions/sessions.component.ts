import { Component, computed, signal, inject, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, RouterLink, ActivatedRoute } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { CommunicationRepository } from '@core/domain/repositories/communication.repository';
import { MentorshipSession, SessionAgendaItem, GroupSessionItem } from '@core/domain/models/session.model';
import { catchError, of } from 'rxjs';
import { VideoCallMetrics } from '@core/domain/models/communication.model';
import { environment } from '@env/environment';

export type SessionTab = 'upcoming' | 'pending' | 'past' | 'cancelled';
export type CalendarViewTab = 'week' | 'month' | 'agenda' | 'list';

export interface CalendarDay {
  date: Date;
  dateString: string;
  dayName: string;
  dayNumber: number;
  isToday: boolean;
  isCurrentMonth?: boolean;
  isSelected?: boolean;
  sessions: MentorshipSession[];
}

@Component({
  selector: 'app-sessions',
  standalone: true,
  imports: [CommonModule, RouterLink, FormsModule],
  templateUrl: './sessions.component.html',
  styleUrl: './sessions.component.scss'
})
export class SessionsComponent implements OnInit {
  private readonly sessionRepo = inject(SessionRepository);
  private readonly commRepo = inject(CommunicationRepository);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);

  readonly allSessions = signal<MentorshipSession[]>([]);
  readonly openGroupSessions = signal<GroupSessionItem[]>([]);
  readonly joinedGroupIds = signal<Set<string>>(new Set());
  readonly busyGroupId = signal<string>('');
  readonly loading = signal<boolean>(true);
  readonly actionLoading = signal<boolean>(false);
  readonly statusFeedback = signal<string>('');

  // Calendar View State
  readonly calTab = signal<CalendarViewTab>('week');
  readonly currentDate = signal<Date>(new Date());
  readonly selectedDayDate = signal<string>(new Date().toISOString().split('T')[0]);

  // Agenda Filters
  readonly agendaFilter = signal<'all' | 'upcoming' | 'completed' | 'cancelled'>('upcoming');
  readonly searchQuery = signal<string>('');

  // List View Tab
  readonly activeTab = signal<SessionTab>('upcoming');
  readonly activeCalendarMenuId = signal<string | null>(null);
  readonly activeOptionsMenuId = signal<string | null>(null);

  // Modals
  readonly selectedDetailSession = signal<MentorshipSession | null>(null);
  readonly showDetailModal = signal<boolean>(false);
  readonly sessionMetrics = signal<VideoCallMetrics | null>(null);
  readonly modalTheme = signal<'dark' | 'light'>(
    (typeof localStorage !== 'undefined' && (localStorage.getItem('pm_modal_theme') as 'dark' | 'light')) || 'dark'
  );

  toggleModalTheme(): void {
    const next = this.modalTheme() === 'dark' ? 'light' : 'dark';
    this.modalTheme.set(next);
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem('pm_modal_theme', next);
    }
  }

  readonly showRescheduleModal = signal<boolean>(false);
  readonly rescheduleDate = signal<string>('');
  readonly rescheduleTime = signal<string>('');

  readonly selectedPrepSession = signal<MentorshipSession | null>(null);
  readonly sessionToCancel = signal<MentorshipSession | null>(null);
  readonly prepAgendaItems = signal<SessionAgendaItem[]>([]);
  readonly isSavingPrepAgenda = signal<boolean>(false);
  readonly prepAgendaSaveNotice = signal<boolean>(false);
  readonly newPrepAgendaTitle = signal<string>('');
  readonly newPrepAgendaDuration = signal<number>(10);
  readonly prepAgendaTotalMinutes = computed(() => {
    return this.prepAgendaItems().reduce((acc, it) => acc + (it.durationMinutes || 0), 0);
  });

  // Computed Metrics
  readonly todayString = computed(() => new Date().toISOString().split('T')[0]);

  readonly scheduledSessions = computed(() => {
    return this.allSessions().filter(s => s.status === 'scheduled' || s.status === 'confirmed');
  });

  readonly todayCount = computed(() => {
    const today = this.todayString();
    return this.scheduledSessions().filter(s => s.date === today || s.scheduledAt?.startsWith(today)).length;
  });

  readonly thisWeekCount = computed(() => {
    const now = new Date();
    const startOfWeek = new Date(now);
    startOfWeek.setDate(now.getDate() - now.getDay());
    startOfWeek.setHours(0, 0, 0, 0);

    const endOfWeek = new Date(startOfWeek);
    endOfWeek.setDate(startOfWeek.getDate() + 6);
    endOfWeek.setHours(23, 59, 59, 999);

    return this.scheduledSessions().filter(s => {
      if (!s.date) return false;
      const d = new Date(s.date + 'T00:00:00');
      return d >= startOfWeek && d <= endOfWeek;
    }).length;
  });

  readonly completedCount = computed(() => {
    return this.allSessions().filter(s => s.status === 'completed').length;
  });

  readonly totalPracticeHours = computed(() => {
    const totalMinutes = this.allSessions()
      .filter(s => s.status === 'completed')
      .reduce((acc, curr) => acc + (curr.durationMinutes || 45), 0);
    return (totalMinutes / 60).toFixed(1);
  });

  readonly upcomingCount = computed(() =>
    this.allSessions().filter(s => (s.status === 'scheduled' || s.status === 'confirmed') && s.bookingStatus !== 'pending_approval').length
  );

  readonly pendingCount = computed(() =>
    this.allSessions().filter(s => s.status === 'pending' || s.bookingStatus === 'pending_approval').length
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
      return list.filter(s => (s.status === 'scheduled' || s.status === 'confirmed') && s.bookingStatus !== 'pending_approval');
    }
    if (tab === 'pending') {
      return list.filter(s => s.status === 'pending' || s.bookingStatus === 'pending_approval');
    }
    if (tab === 'past') {
      return list.filter(s => s.status === 'completed');
    }
    return list.filter(s => s.status === 'cancelled');
  });

  // Dynamic Period Title
  readonly periodTitle = computed(() => {
    const date = this.currentDate();
    const tab = this.calTab();

    if (tab === 'month') {
      return date.toLocaleDateString('en-US', { month: 'long', year: 'numeric' });
    }

    if (tab === 'week') {
      const start = new Date(date);
      start.setDate(date.getDate() - date.getDay());
      const end = new Date(start);
      end.setDate(start.getDate() + 6);

      const startMonth = start.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
      const endMonth = end.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
      return `${startMonth} – ${endMonth}`;
    }

    return date.toLocaleDateString('en-US', { month: 'long', year: 'numeric' });
  });

  // Week Grid Computation (7 days Sun - Sat)
  readonly weekDays = computed<CalendarDay[]>(() => {
    const curr = this.currentDate();
    const allSessions = this.allSessions();
    const today = this.todayString();

    const startOfWeek = new Date(curr);
    startOfWeek.setDate(curr.getDate() - curr.getDay());

    const days: CalendarDay[] = [];
    const dayNames = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];

    for (let i = 0; i < 7; i++) {
      const d = new Date(startOfWeek);
      d.setDate(startOfWeek.getDate() + i);

      const year = d.getFullYear();
      const month = String(d.getMonth() + 1).padStart(2, '0');
      const dayNum = String(d.getDate()).padStart(2, '0');
      const dateString = `${year}-${month}-${dayNum}`;

      const daySessions = allSessions.filter(s => s.date === dateString || s.scheduledAt?.startsWith(dateString));

      days.push({
        date: d,
        dateString,
        dayName: dayNames[i],
        dayNumber: d.getDate(),
        isToday: dateString === today,
        isSelected: dateString === this.selectedDayDate(),
        sessions: daySessions
      });
    }

    return days;
  });

  // Month Grid Computation (35 or 42 cells)
  readonly monthGrid = computed<CalendarDay[]>(() => {
    const curr = this.currentDate();
    const year = curr.getFullYear();
    const month = curr.getMonth();
    const today = this.todayString();
    const allSessions = this.allSessions();

    const firstDayOfMonth = new Date(year, month, 1);
    const startDayOfWeek = firstDayOfMonth.getDay();
    const daysInMonth = new Date(year, month + 1, 0).getDate();

    const grid: CalendarDay[] = [];
    const dayNames = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];

    // Previous month leading days
    const prevMonthDays = new Date(year, month, 0).getDate();
    for (let i = startDayOfWeek - 1; i >= 0; i--) {
      const d = new Date(year, month - 1, prevMonthDays - i);
      const dateString = d.toISOString().split('T')[0];
      grid.push({
        date: d,
        dateString,
        dayName: dayNames[d.getDay()],
        dayNumber: d.getDate(),
        isToday: dateString === today,
        isCurrentMonth: false,
        isSelected: dateString === this.selectedDayDate(),
        sessions: allSessions.filter(s => s.date === dateString)
      });
    }

    // Current month days
    for (let i = 1; i <= daysInMonth; i++) {
      const d = new Date(year, month, i);
      const dateString = `${year}-${String(month + 1).padStart(2, '0')}-${String(i).padStart(2, '0')}`;
      grid.push({
        date: d,
        dateString,
        dayName: dayNames[d.getDay()],
        dayNumber: i,
        isToday: dateString === today,
        isCurrentMonth: true,
        isSelected: dateString === this.selectedDayDate(),
        sessions: allSessions.filter(s => s.date === dateString)
      });
    }

    // Next month trailing days
    const remaining = 35 - grid.length > 0 ? 35 - grid.length : (42 - grid.length > 0 ? 42 - grid.length : 0);
    for (let i = 1; i <= remaining; i++) {
      const d = new Date(year, month + 1, i);
      const dateString = d.toISOString().split('T')[0];
      grid.push({
        date: d,
        dateString,
        dayName: dayNames[d.getDay()],
        dayNumber: i,
        isToday: dateString === today,
        isCurrentMonth: false,
        isSelected: dateString === this.selectedDayDate(),
        sessions: allSessions.filter(s => s.date === dateString)
      });
    }

    return grid;
  });

  // Selected Day Sessions (for month view inspector drawer)
  readonly selectedDaySessions = computed(() => {
    const selDate = this.selectedDayDate();
    return this.allSessions().filter(s => s.date === selDate || s.scheduledAt?.startsWith(selDate));
  });

  readonly selectedDayFormatted = computed(() => {
    const [y, m, d] = this.selectedDayDate().split('-');
    if (!y || !m || !d) return 'Selected Date';
    const date = new Date(parseInt(y, 10), parseInt(m, 10) - 1, parseInt(d, 10));
    return date.toLocaleDateString('en-US', { weekday: 'long', month: 'short', day: 'numeric', year: 'numeric' });
  });

  // Agenda Filtered List
  readonly agendaList = computed(() => {
    const filter = this.agendaFilter();
    const query = this.searchQuery().toLowerCase().trim();
    const today = this.todayString();

    let list = this.allSessions();

    if (filter === 'upcoming') {
      list = list.filter(s => (s.status === 'scheduled' || s.status === 'confirmed' || s.status === 'in_progress') && (!s.date || s.date >= today));
    } else if (filter === 'completed') {
      list = list.filter(s => s.status === 'completed');
    } else if (filter === 'cancelled') {
      list = list.filter(s => s.status === 'cancelled');
    }

    if (query) {
      list = list.filter(s =>
        (s.mentorName && s.mentorName.toLowerCase().includes(query)) ||
        (s.topic && s.topic.toLowerCase().includes(query)) ||
        (s.notes && s.notes.toLowerCase().includes(query))
      );
    }

    return list.sort((a, b) => {
      const dateA = a.date || a.scheduledAt || '';
      const dateB = b.date || b.scheduledAt || '';
      return filter === 'completed' ? dateB.localeCompare(dateA) : dateA.localeCompare(dateB);
    });
  });

  ngOnInit(): void {
    this.route.queryParamMap.subscribe(params => {
      const view = params.get('view') as CalendarViewTab;
      if (view && ['week', 'month', 'agenda', 'list'].includes(view)) {
        this.calTab.set(view);
      }
      const tab = params.get('tab') as SessionTab;
      if (tab && ['upcoming', 'pending', 'past', 'cancelled'].includes(tab)) {
        this.activeTab.set(tab);
        if (!view) {
          this.calTab.set('list');
        }
      }
    });

    // Check if routed specifically through /mentee/calendar or /member/calendar
    if ((this.router.url.includes('/mentee/calendar') || this.router.url.includes('/mentee/calendar')) && !this.route.snapshot.queryParamMap.has('view')) {
      this.calTab.set('week');
    }

    this.loadSessions();
  }

  loadSessions(): void {
    this.loading.set(true);
    this.sessionRepo.getSessions().subscribe({
      next: (sessions) => {
        this.allSessions.set(sessions || []);
        this.loading.set(false);
      },
      error: () => {
        this.allSessions.set([]);
        this.loading.set(false);
      }
    });

    this.sessionRepo.listGroupSessions().pipe(catchError(() => of([]))).subscribe(gs => {
      this.openGroupSessions.set(gs);
    });
  }

  joinGroupSession(gs: GroupSessionItem): void {
    this.busyGroupId.set(gs.id);
    this.sessionRepo.joinGroupSession(gs.id).subscribe({
      next: () => {
        this.busyGroupId.set('');
        this.joinedGroupIds.update(set => new Set([...set, gs.id]));
        this.openGroupSessions.update(list =>
          list.map(item => item.id === gs.id ? { ...item, participant_count: (item.participant_count || 0) + 1 } : item)
        );
        this.statusFeedback.set(`Joined group session "${gs.topic}"!`);
        setTimeout(() => this.statusFeedback.set(''), 4000);
        this.loadSessions();
      },
      error: (err) => {
        this.busyGroupId.set('');
        this.statusFeedback.set(err?.error?.error || err?.error?.message || 'Unable to join group session.');
        setTimeout(() => this.statusFeedback.set(''), 4000);
      }
    });
  }

  leaveGroupSession(gs: GroupSessionItem): void {
    this.busyGroupId.set(gs.id);
    this.sessionRepo.leaveGroupSession(gs.id).subscribe({
      next: () => {
        this.busyGroupId.set('');
        this.joinedGroupIds.update(set => {
          const next = new Set(set);
          next.delete(gs.id);
          return next;
        });
        this.openGroupSessions.update(list =>
          list.map(item => item.id === gs.id ? { ...item, participant_count: Math.max(0, (item.participant_count || 1) - 1) } : item)
        );
        this.statusFeedback.set(`Left group session "${gs.topic}".`);
        setTimeout(() => this.statusFeedback.set(''), 4000);
        this.loadSessions();
      },
      error: (err) => {
        this.busyGroupId.set('');
        this.statusFeedback.set(err?.error?.error || 'Unable to leave group session.');
        setTimeout(() => this.statusFeedback.set(''), 4000);
      }
    });
  }

  // Navigation Methods
  prevPeriod(): void {
    const curr = new Date(this.currentDate());
    if (this.calTab() === 'month') {
      curr.setMonth(curr.getMonth() - 1);
    } else {
      curr.setDate(curr.getDate() - 7);
    }
    this.currentDate.set(curr);
  }

  nextPeriod(): void {
    const curr = new Date(this.currentDate());
    if (this.calTab() === 'month') {
      curr.setMonth(curr.getMonth() + 1);
    } else {
      curr.setDate(curr.getDate() + 7);
    }
    this.currentDate.set(curr);
  }

  goToToday(): void {
    this.currentDate.set(new Date());
    this.selectedDayDate.set(this.todayString());
  }

  selectDay(dateString: string): void {
    this.selectedDayDate.set(dateString);
  }

  setCalTab(tab: CalendarViewTab): void {
    this.calTab.set(tab);
    this.activeCalendarMenuId.set(null);
    this.activeOptionsMenuId.set(null);
  }

  setTab(tab: SessionTab): void {
    this.activeTab.set(tab);
    this.activeCalendarMenuId.set(null);
    this.activeOptionsMenuId.set(null);
  }

  // Detail Modal Actions
  openSessionDetail(session: MentorshipSession): void {
    this.selectedDetailSession.set(session);
    this.sessionMetrics.set(null);
    this.showDetailModal.set(true);
    if (session.id) {
      this.commRepo.getVideoCallMetrics(session.id).subscribe({
        next: (m) => this.sessionMetrics.set(m),
        error: () => {}
      });
    }
  }

  closeSessionDetail(): void {
    this.showDetailModal.set(false);
    this.selectedDetailSession.set(null);
    this.sessionMetrics.set(null);
  }

  // Reschedule Modal Actions
  openReschedule(session: MentorshipSession): void {
    this.selectedDetailSession.set(session);
    this.rescheduleDate.set(session.date || this.todayString());
    this.rescheduleTime.set(session.time || '14:00');
    this.showRescheduleModal.set(true);
  }

  closeReschedule(): void {
    this.showRescheduleModal.set(false);
  }

  confirmReschedule(): void {
    const s = this.selectedDetailSession();
    if (!s) return;

    const newDate = `${this.rescheduleDate()}T${this.rescheduleTime()}:00Z`;
    this.actionLoading.set(true);

    this.sessionRepo.rescheduleSession(s.id, newDate).subscribe({
      next: () => {
        this.actionLoading.set(false);
        this.showRescheduleModal.set(false);
        this.statusFeedback.set('Reschedule request submitted successfully!');
        this.allSessions.update(list =>
          list.map(item => item.id === s.id ? { ...item, date: this.rescheduleDate(), time: this.rescheduleTime() } : item)
        );
        setTimeout(() => this.statusFeedback.set(''), 4000);
      },
      error: (err) => {
        this.actionLoading.set(false);
        this.statusFeedback.set(err?.error?.error || 'Failed to reschedule session. Please try again.');
        setTimeout(() => this.statusFeedback.set(''), 4000);
      }
    });
  }

  joinRoom(session: MentorshipSession): void {
    this.startExternalMeeting(session);
  }

  startExternalMeeting(session: MentorshipSession, event?: Event): void {
    if (event) event.stopPropagation();
    this.statusFeedback.set('Opening ProLead Meet call in a new tab…');

    const meetBase = environment.proleadMeetUrl || 'https://meet.proleadsolutions.co';
    const sanitizeMeetUrl = (raw: string): string => {
      if (!raw) return '';
      if (environment.production) {
        return raw.replace(/https?:\/\/localhost:(?:4201|45731)/g, meetBase);
      }
      return raw.replace('localhost:4201', 'localhost:45731');
    };

    const directUrl = session.roomUrl || session.meetingLink;
    if (directUrl && (directUrl.includes('/room/') || directUrl.includes('/meet/'))) {
      const fixedUrl = sanitizeMeetUrl(directUrl);
      window.open(fixedUrl, '_blank', 'noopener,noreferrer');
      this.statusFeedback.set('ProLead Meet launched in external tab.');
      setTimeout(() => this.statusFeedback.set(''), 4000);
      return;
    }

    if (!session.id) {
      const fallback = `${meetBase}/room/pro-pm-${Date.now() % 100000}`;
      window.open(fallback, '_blank', 'noopener,noreferrer');
      this.statusFeedback.set('ProLead Meet launched in external tab.');
      setTimeout(() => this.statusFeedback.set(''), 4000);
      return;
    }

    this.commRepo.getVideoRoomCredentials(session.id).subscribe({
      next: (creds) => {
        let url = creds.roomUrl || creds.room_url || `${meetBase}/room/pro-sess-${session.id}`;
        url = sanitizeMeetUrl(url);
        window.open(url, '_blank', 'noopener,noreferrer');
        this.statusFeedback.set('ProLead Meet launched in external tab.');
        setTimeout(() => this.statusFeedback.set(''), 4000);
      },
      error: () => {
        const fallback = `${meetBase}/room/pro-sess-${session.id}`;
        window.open(fallback, '_blank', 'noopener,noreferrer');
        this.statusFeedback.set('ProLead Meet launched in external tab.');
        setTimeout(() => this.statusFeedback.set(''), 4000);
      }
    });
  }

  // Calendar Export
  exportICS(session?: MentorshipSession): void {
    const s = session || this.selectedDetailSession();
    if (!s) return;

    const summary = `ProMentor: ${s.topic || 'Mentorship Session'} with ${s.mentorName}`;
    const description = `Executive mentorship strategy session on ProMentor with ${s.mentorName}. Join call: ${s.roomUrl || 'https://promentor.app'}`;
    const dateFormatted = s.date ? s.date.replace(/-/g, '') : '20261020';
    const dtStart = `${dateFormatted}T140000Z`;
    const dtEnd = `${dateFormatted}T144500Z`;

    const icsContent = [
      'BEGIN:VCALENDAR',
      'VERSION:2.0',
      'PRODID:-//ProMentor//Mentee Calendar//EN',
      'BEGIN:VEVENT',
      `SUMMARY:${summary}`,
      `DESCRIPTION:${description}`,
      `DTSTART:${dtStart}`,
      `DTEND:${dtEnd}`,
      `LOCATION:${s.roomUrl || 'Online Video Room'}`,
      'STATUS:CONFIRMED',
      'END:VEVENT',
      'END:VCALENDAR'
    ].join('\r\n');

    const blob = new Blob([icsContent], { type: 'text/calendar;charset=utf-8' });
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `promentor-session-${s.mentorName.replace(/\s+/g, '-').toLowerCase()}-${s.id || 'invite'}.ics`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    window.URL.revokeObjectURL(url);
  }

  // Existing Date & Time Helpers
  getSessionDate(s: MentorshipSession): Date {
    if (s.scheduledAt) {
      const d = new Date(s.scheduledAt);
      if (!isNaN(d.getTime())) return d;
    }
    if (s.date) {
      const base = new Date(s.date);
      if (!isNaN(base.getTime())) {
        if (s.time) {
          const match = s.time.match(/(\d+):(\d+)\s*(AM|PM)?/i);
          if (match) {
            let h = parseInt(match[1], 10);
            const m = parseInt(match[2], 10);
            const ap = match[3]?.toUpperCase();
            if (ap === 'PM' && h < 12) h += 12;
            if (ap === 'AM' && h === 12) h = 0;
            base.setHours(h, m, 0, 0);
          }
        }
        return base;
      }
    }
    return new Date();
  }

  getEndTime(s: MentorshipSession): Date {
    const start = this.getSessionDate(s);
    return new Date(start.getTime() + (s.durationMinutes || 45) * 60000);
  }

  getDay(s: MentorshipSession): string {
    const d = this.getSessionDate(s);
    return d.getDate().toString().padStart(2, '0');
  }

  getMonth(s: MentorshipSession): string {
    const d = this.getSessionDate(s);
    return d.toLocaleDateString('en-US', { month: 'short' }).toUpperCase();
  }

  getDayOfWeek(s: MentorshipSession): string {
    const d = this.getSessionDate(s);
    return d.toLocaleDateString('en-US', { weekday: 'short' }).toUpperCase();
  }

  getTimeRange(s: MentorshipSession): string {
    const start = this.getSessionDate(s);
    const end = this.getEndTime(s);
    const formatTime = (d: Date) => d.toLocaleTimeString('en-US', { hour: '2-digit', minute: '2-digit' });
    return `${formatTime(start)} – ${formatTime(end)}`;
  }

  getRelativeTime(s: MentorshipSession): { label: string; isImminent: boolean } {
    if (s.status === 'completed') return { label: 'Completed', isImminent: false };
    if (s.status === 'cancelled') return { label: 'Cancelled', isImminent: false };

    const start = this.getSessionDate(s);
    const now = new Date();
    const diffMs = start.getTime() - now.getTime();
    const diffMins = Math.round(diffMs / 60000);

    if (diffMins <= 0 && diffMins > -(s.durationMinutes || 45)) {
      return { label: '● Live now', isImminent: true };
    }
    if (diffMins > 0 && diffMins <= 15) {
      return { label: `Starts in ${diffMins}m`, isImminent: true };
    }
    if (diffMins > 15 && diffMins < 60) {
      return { label: `Starts in ${diffMins}m`, isImminent: false };
    }
    if (diffMins >= 60 && diffMins < 1440) {
      const hours = Math.floor(diffMins / 60);
      return { label: `Starts in ${hours}h`, isImminent: false };
    }
    const days = Math.round(diffMins / 1440);
    if (days === 1) return { label: 'Tomorrow', isImminent: false };
    if (days > 1) return { label: `In ${days} days`, isImminent: false };

    return { label: 'Upcoming', isImminent: false };
  }

  isRoomOpen(s: MentorshipSession): boolean {
    const start = this.getSessionDate(s);
    const now = new Date();
    const diffMins = (start.getTime() - now.getTime()) / 60000;
    return diffMins <= 15 && diffMins > -(s.durationMinutes || 45);
  }

  getSessionTopics(s: MentorshipSession): string[] {
    if (s.topic?.toLowerCase().includes('strategy')) {
      return ['Mentorship Strategy', 'System Design', 'Career Growth'];
    }
    if (s.topic?.toLowerCase().includes('architecture')) {
      return ['Cloud Architecture', 'Scalability', 'Microservices'];
    }
    return ['Career Roadmap', 'Technical Guidance'];
  }

  getPillClass(s: MentorshipSession): string {
    if (s.status === 'pending' || s.bookingStatus === 'pending_approval') return 'pill-blue';
    if (s.status === 'confirmed' || s.status === 'scheduled') return 'pill-ok';
    if (s.status === 'completed') return 'pill-ok';
    return 'pill-bad';
  }

  getPillLabel(s: MentorshipSession): string {
    if (s.status === 'pending' || s.bookingStatus === 'pending_approval') return 'Pending confirmation';
    if (s.status === 'confirmed' || s.status === 'scheduled') return 'Confirmed';
    if (s.status === 'completed') return 'Completed';
    return 'Cancelled';
  }

  toggleCalendarMenu(sessionId: string, event: MouseEvent): void {
    event.stopPropagation();
    if (this.activeCalendarMenuId() === sessionId) {
      this.activeCalendarMenuId.set(null);
    } else {
      this.activeCalendarMenuId.set(sessionId);
      this.activeOptionsMenuId.set(null);
    }
  }

  toggleOptionsMenu(sessionId: string, event: MouseEvent): void {
    event.stopPropagation();
    if (this.activeOptionsMenuId() === sessionId) {
      this.activeOptionsMenuId.set(null);
    } else {
      this.activeOptionsMenuId.set(sessionId);
      this.activeCalendarMenuId.set(null);
    }
  }

  addToGoogleCalendar(s: MentorshipSession): void {
    const start = this.getSessionDate(s);
    const end = this.getEndTime(s);
    const formatGCalDate = (d: Date) => d.toISOString().replace(/[-:]/g, '').split('.')[0] + 'Z';

    const title = encodeURIComponent(`${s.topic || 'Mentorship Session'} with ${s.mentorName}`);
    const details = encodeURIComponent(`Mentorship Strategy Session with ${s.mentorName} (${s.mentorTitle || 'Mentor'}).\nMeeting Link: ${s.roomUrl || ''}`);
    const location = encodeURIComponent(s.roomUrl || 'ProMentor Video Room');
    const dates = `${formatGCalDate(start)}/${formatGCalDate(end)}`;

    const url = `https://calendar.google.com/calendar/render?action=TEMPLATE&text=${title}&dates=${dates}&details=${details}&location=${location}`;
    window.open(url, '_blank');
    this.activeCalendarMenuId.set(null);
  }

  downloadIcsFile(s: MentorshipSession): void {
    this.exportICS(s);
    this.activeCalendarMenuId.set(null);
  }

  // Prep Modal Actions
  openPrepModal(s: MentorshipSession): void {
    this.selectedPrepSession.set(s);
    this.prepAgendaSaveNotice.set(false);
    this.newPrepAgendaTitle.set('');

    this.sessionRepo.getAgenda(s.id).subscribe({
      next: (ag) => {
        if (ag?.items && ag.items.length > 0) {
          this.prepAgendaItems.set(ag.items);
        } else {
          const defaultItems: SessionAgendaItem[] = [
            { id: '1', title: 'Warm-up & Context Alignment', durationMinutes: 5, completed: false },
            { id: '2', title: `Deep Dive: ${s.topic || 'Core Strategy & Architecture'}`, durationMinutes: 25, completed: false },
            { id: '3', title: `Strategic Feedback & Recommendations from ${s.mentorName}`, durationMinutes: 10, completed: false },
            { id: '4', title: 'Action Plan & Next Sprint Deliverables', durationMinutes: 5, completed: false }
          ];
          this.prepAgendaItems.set(defaultItems);
        }
      },
      error: () => {
        const defaultItems: SessionAgendaItem[] = [
          { id: '1', title: 'Warm-up & Context Alignment', durationMinutes: 5, completed: false },
          { id: '2', title: `Deep Dive: ${s.topic || 'Core Strategy & Architecture'}`, durationMinutes: 25, completed: false },
          { id: '3', title: `Strategic Feedback & Recommendations from ${s.mentorName}`, durationMinutes: 10, completed: false },
          { id: '4', title: 'Action Plan & Next Sprint Deliverables', durationMinutes: 5, completed: false }
        ];
        this.prepAgendaItems.set(defaultItems);
      }
    });
  }

  addPrepAgendaItem(): void {
    const title = this.newPrepAgendaTitle().trim();
    if (!title) return;
    const dur = this.newPrepAgendaDuration() || 10;
    const newItem: SessionAgendaItem = {
      id: 'ag_' + Date.now(),
      title,
      durationMinutes: dur,
      completed: false
    };
    this.prepAgendaItems.update(list => [...list, newItem]);
    this.newPrepAgendaTitle.set('');
    this.savePrepAgenda();
  }

  removePrepAgendaItem(index: number): void {
    this.prepAgendaItems.update(list => list.filter((_, i) => i !== index));
    this.savePrepAgenda();
  }

  resetPrepAgendaToTemplate(): void {
    const s = this.selectedPrepSession();
    if (!s) return;
    const defaultItems: SessionAgendaItem[] = [
      { id: '1', title: 'Warm-up & Context Alignment', durationMinutes: 5, completed: false },
      { id: '2', title: `Deep Dive: ${s.topic || 'Core Strategy & Architecture'}`, durationMinutes: 25, completed: false },
      { id: '3', title: `Strategic Feedback & Recommendations from ${s.mentorName}`, durationMinutes: 10, completed: false },
      { id: '4', title: 'Action Plan & Next Sprint Deliverables', durationMinutes: 5, completed: false }
    ];
    this.prepAgendaItems.set(defaultItems);
    this.savePrepAgenda();
  }

  savePrepAgenda(): void {
    const s = this.selectedPrepSession();
    if (!s) return;
    this.isSavingPrepAgenda.set(true);
    this.sessionRepo.saveAgenda(s.id, this.prepAgendaItems()).subscribe({
      next: () => {
        this.isSavingPrepAgenda.set(false);
        this.prepAgendaSaveNotice.set(true);
        setTimeout(() => this.prepAgendaSaveNotice.set(false), 3000);
      },
      error: () => {
        this.isSavingPrepAgenda.set(false);
      }
    });
  }

  closePrepModal(): void {
    this.selectedPrepSession.set(null);
  }

  // Cancel Modal Actions
  promptCancelSession(s: MentorshipSession): void {
    this.sessionToCancel.set(s);
    this.activeOptionsMenuId.set(null);
  }

  closeCancelModal(): void {
    this.sessionToCancel.set(null);
  }

  confirmCancelSession(): void {
    const s = this.sessionToCancel();
    if (!s) return;

    this.sessionRepo.updateSessionStatus(s.id, 'cancelled').subscribe({
      next: () => {
        this.allSessions.update(list =>
          list.map(item => item.id === s.id ? { ...item, status: 'cancelled' } : item)
        );
        this.statusFeedback.set('Session successfully cancelled.');
        setTimeout(() => this.statusFeedback.set(''), 4000);
        this.closeCancelModal();
      },
      error: (err) => {
        this.statusFeedback.set(err?.error?.error || 'Failed to cancel session.');
        setTimeout(() => this.statusFeedback.set(''), 4000);
        this.closeCancelModal();
      }
    });
  }

  confirmSession(s: MentorshipSession): void {
    this.sessionRepo.updateSessionStatus(s.id, 'confirmed').subscribe({
      next: () => {
        this.allSessions.update(list =>
          list.map(item => item.id === s.id ? { ...item, status: 'confirmed' } : item)
        );
        this.statusFeedback.set('Session confirmed.');
        setTimeout(() => this.statusFeedback.set(''), 4000);
      }
    });
  }

  onImgError(event: Event): void {
    const img = event.target as HTMLImageElement;
    if (img && !img.src.endsWith('/images/avatars/default.svg')) {
      img.src = '/images/avatars/default.svg';
    }
  }
}

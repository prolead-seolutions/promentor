import { Component, inject, OnInit, signal, computed } from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { CommunicationRepository } from '@core/domain/repositories/communication.repository';
import { MentorshipSession, MentorAvailabilitySlot, GroupSessionItem } from '@core/domain/models/session.model';
import { AppStore } from '@presentation/state/app.store';
import { catchError, of } from 'rxjs';
import { VideoCallMetrics } from '@core/domain/models/communication.model';
import { environment } from '@env/environment';

export interface CalendarDay {
  date: Date;
  dateString: string;
  dayName: string;
  dayNumber: number;
  isToday: boolean;
  isCurrentMonth?: boolean;
  isSelected?: boolean;
  sessions: MentorshipSession[];
  slots: MentorAvailabilitySlot[];
}

@Component({
  selector: 'app-mentor-sessions',
  standalone: true,
  imports: [CommonModule, RouterLink, FormsModule],
  templateUrl: './mentor-sessions.component.html',
  styleUrl: './mentor-sessions.component.scss'
})
export class MentorSessionsComponent implements OnInit {
  private readonly sessionRepo = inject(SessionRepository);
  private readonly commRepo = inject(CommunicationRepository);
  private readonly router = inject(Router);
  private readonly store = inject(AppStore);

  readonly groupSessions = signal<GroupSessionItem[]>([]);
  readonly showGroupModal = signal<boolean>(false);
  readonly savingGroup = signal<boolean>(false);
  readonly groupError = signal<string>('');
  readonly groupTopic = signal<string>('');
  readonly groupDate = signal<string>(new Date(Date.now() + 86400000).toISOString().slice(0, 10));
  readonly groupStartTime = signal<string>('17:00');
  readonly groupEndTime = signal<string>('18:00');
  readonly groupCapacity = signal<number>(12);
  readonly groupNotes = signal<string>('');

  readonly sessionMetrics = signal<VideoCallMetrics | null>(null);
  readonly calTab = signal<'week' | 'month' | 'agenda'>('week');
  readonly currentDate = signal<Date>(new Date());
  readonly selectedDayDate = signal<string>(new Date().toISOString().split('T')[0]);

  readonly sessions = signal<MentorshipSession[]>([]);
  readonly availabilitySlots = signal<MentorAvailabilitySlot[]>([]);
  readonly loading = signal<boolean>(true);
  readonly actionLoading = signal<boolean>(false);
  readonly statusFeedback = signal<string>('');

  // Agenda Filters
  readonly agendaFilter = signal<'all' | 'upcoming' | 'completed' | 'cancelled'>('upcoming');
  readonly searchQuery = signal<string>('');

  // Modals
  readonly selectedSession = signal<MentorshipSession | null>(null);
  readonly showDetailModal = signal<boolean>(false);
  readonly showRescheduleModal = signal<boolean>(false);
  readonly rescheduleDate = signal<string>('');
  readonly rescheduleTime = signal<string>('');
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

  // Computed Metrics
  readonly todayString = computed(() => new Date().toISOString().split('T')[0]);

  readonly scheduledSessions = computed(() => {
    return this.sessions().filter(s => s.status === 'scheduled' || s.status === 'confirmed');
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
    return this.sessions().filter(s => s.status === 'completed').length;
  });

  readonly totalPracticeHours = computed(() => {
    const totalMinutes = this.sessions()
      .filter(s => s.status === 'completed')
      .reduce((acc, curr) => acc + (curr.durationMinutes || 45), 0);
    return (totalMinutes / 60).toFixed(1);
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

  // Week Grid Computation
  readonly weekDays = computed<CalendarDay[]>(() => {
    const curr = this.currentDate();
    const allSessions = this.sessions();
    const slots = this.availabilitySlots();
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

      const daySessions = allSessions.filter(
        s => s.date === dateString || (s.scheduledAt && s.scheduledAt.slice(0, 10) === dateString)
      );
      const daySlots = slots.filter(sl => sl.dayOfWeek === i);

      days.push({
        date: d,
        dateString,
        dayName: dayNames[i],
        dayNumber: d.getDate(),
        isToday: dateString === today,
        isSelected: dateString === this.selectedDayDate(),
        sessions: daySessions,
        slots: daySlots
      });
    }

    return days;
  });

  // Month Grid Computation
  readonly monthGrid = computed<CalendarDay[]>(() => {
    const curr = this.currentDate();
    const year = curr.getFullYear();
    const month = curr.getMonth();
    const today = this.todayString();
    const allSessions = this.sessions();
    const slots = this.availabilitySlots();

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
        sessions: allSessions.filter(s => s.date === dateString),
        slots: []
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
        sessions: allSessions.filter(s => s.date === dateString),
        slots: slots.filter(sl => sl.dayOfWeek === d.getDay())
      });
    }

    // Next month trailing days to complete 35 or 42 cells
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
        sessions: allSessions.filter(s => s.date === dateString),
        slots: []
      });
    }

    return grid;
  });

  // Selected Day Sessions (for month view inspector)
  readonly selectedDaySessions = computed(() => {
    const selDate = this.selectedDayDate();
    return this.sessions().filter(s => s.date === selDate || s.scheduledAt?.startsWith(selDate));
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

    let list = this.sessions();

    if (filter === 'upcoming') {
      list = list.filter(s => (s.status === 'scheduled' || s.status === 'confirmed' || s.status === 'in_progress') && (!s.date || s.date >= today));
    } else if (filter === 'completed') {
      list = list.filter(s => s.status === 'completed');
    } else if (filter === 'cancelled') {
      list = list.filter(s => s.status === 'cancelled');
    }

    if (query) {
      list = list.filter(s =>
        (s.menteeName && s.menteeName.toLowerCase().includes(query)) ||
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
    this.loadData();
  }

  loadData(): void {
    this.loading.set(true);
    this.sessionRepo.getSessions(undefined, 'mentor').subscribe({
      next: (list) => {
        this.sessions.set(list || []);
        this.loading.set(false);
      },
      error: () => {
        this.sessions.set([]);
        this.loading.set(false);
      }
    });

    this.sessionRepo.getFullAvailability().subscribe({
      next: (full: any) => {
        const tz = full?.settings?.timezone || 'UTC';
        const slots: MentorAvailabilitySlot[] = [];
        if (Array.isArray(full?.schedule)) {
          for (const day of full.schedule) {
            if (day?.active && Array.isArray(day.slots)) {
              for (const sl of day.slots) {
                slots.push({
                  dayOfWeek: Number(day.day_of_week),
                  startTime: sl.start_time || sl.startTime || '09:00',
                  endTime: sl.end_time || sl.endTime || '17:00',
                  timezone: tz
                });
              }
            }
          }
        }
        if (slots.length > 0) {
          this.availabilitySlots.set(slots);
          return;
        }
        this.sessionRepo.getAvailability().subscribe({
          next: (raw) => this.availabilitySlots.set(raw || []),
          error: () => this.availabilitySlots.set([])
        });
      },
      error: () => {
        this.sessionRepo.getAvailability().subscribe({
          next: (raw) => this.availabilitySlots.set(raw || []),
          error: () => this.availabilitySlots.set([])
        });
      }
    });

    const mentorId = this.store.currentUser()?.id || '';
    if (mentorId) {
      this.sessionRepo.listGroupSessions(mentorId).pipe(catchError(() => of([]))).subscribe(list => {
        this.groupSessions.set(list);
      });
    }
  }

  openGroupModal(): void {
    this.groupTopic.set('');
    this.groupDate.set(new Date(Date.now() + 86400000).toISOString().slice(0, 10));
    this.groupStartTime.set('17:00');
    this.groupEndTime.set('18:00');
    this.groupCapacity.set(12);
    this.groupNotes.set('');
    this.groupError.set('');
    this.showGroupModal.set(true);
  }

  createGroupSession(): void {
    const topic = this.groupTopic().trim();
    if (!topic) {
      this.groupError.set('Please enter a topic for the group session.');
      return;
    }
    this.savingGroup.set(true);
    this.groupError.set('');

    const start = this.groupStartTime().length === 5 ? `${this.groupStartTime()}:00` : this.groupStartTime();
    const end = this.groupEndTime().length === 5 ? `${this.groupEndTime()}:00` : this.groupEndTime();

    this.sessionRepo.createGroupSession({
      topic,
      session_date: this.groupDate(),
      start_time: start,
      end_time: end,
      capacity: Math.max(2, Number(this.groupCapacity()) || 10),
      notes: this.groupNotes().trim()
    }).subscribe({
      next: (created) => {
        this.savingGroup.set(false);
        this.groupSessions.update(list => [created, ...list]);
        this.showGroupModal.set(false);
        this.statusFeedback.set(`Group session "${created.topic}" scheduled (${created.capacity} seats)!`);
        setTimeout(() => this.statusFeedback.set(''), 4000);
        this.loadData();
      },
      error: (err) => {
        this.savingGroup.set(false);
        this.groupError.set(err?.error?.error || err?.error?.message || 'Failed to schedule group session.');
      }
    });
  }

  // Navigation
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

  // Detail Modal Actions
  openSessionDetail(session: MentorshipSession): void {
    this.selectedSession.set(session);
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
    this.selectedSession.set(null);
    this.sessionMetrics.set(null);
  }

  openReschedule(session: MentorshipSession): void {
    this.selectedSession.set(session);
    this.rescheduleDate.set(session.date || this.todayString());
    this.rescheduleTime.set('14:00');
    this.showRescheduleModal.set(true);
  }

  closeReschedule(): void {
    this.showRescheduleModal.set(false);
  }

  confirmReschedule(): void {
    const s = this.selectedSession();
    if (!s) return;

    const newDate = `${this.rescheduleDate()}T${this.rescheduleTime()}:00Z`;
    this.actionLoading.set(true);

    this.sessionRepo.rescheduleSession(s.id, newDate).subscribe({
      next: (updated) => {
        this.actionLoading.set(false);
        this.showRescheduleModal.set(false);
        this.statusFeedback.set('Session successfully rescheduled!');
        this.sessions.update(list => list.map(item => item.id === s.id ? { ...item, date: this.rescheduleDate(), time: this.rescheduleTime() } : item));
        setTimeout(() => this.statusFeedback.set(''), 4000);
      },
      error: (err) => {
        this.actionLoading.set(false);
        this.statusFeedback.set(err?.error?.error || 'Failed to reschedule session. Please try again.');
        setTimeout(() => this.statusFeedback.set(''), 4000);
      }
    });
  }

  markCompleted(session: MentorshipSession): void {
    this.actionLoading.set(true);
    this.sessionRepo.completeSession(session.id).subscribe({
      next: () => {
        this.actionLoading.set(false);
        this.statusFeedback.set('Session marked as completed!');
        this.sessions.update(list => list.map(s => s.id === session.id ? { ...s, status: 'completed' } : s));
        if (this.selectedSession()?.id === session.id) {
          this.selectedSession.update(curr => curr ? { ...curr, status: 'completed' } : null);
        }
        setTimeout(() => this.statusFeedback.set(''), 4000);
      },
      error: (err) => {
        this.actionLoading.set(false);
        this.statusFeedback.set(err?.error?.error || 'Failed to complete session.');
        setTimeout(() => this.statusFeedback.set(''), 4000);
      }
    });
  }

  cancelSession(session: MentorshipSession): void {
    if (!confirm(`Are you sure you want to cancel the session with ${session.menteeName}?`)) return;

    this.actionLoading.set(true);
    this.sessionRepo.updateSessionStatus(session.id, 'cancelled').subscribe({
      next: () => {
        this.actionLoading.set(false);
        this.statusFeedback.set('Session cancelled.');
        this.sessions.update(list => list.map(s => s.id === session.id ? { ...s, status: 'cancelled' } : s));
        if (this.selectedSession()?.id === session.id) {
          this.selectedSession.update(curr => curr ? { ...curr, status: 'cancelled' } : null);
        }
        setTimeout(() => this.statusFeedback.set(''), 4000);
      },
      error: (err) => {
        this.actionLoading.set(false);
        this.statusFeedback.set(err?.error?.error || 'Failed to cancel session.');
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

  formatSlotTime(timeStr?: string): string {
    if (!timeStr) return '';
    const parts = timeStr.split(':');
    return parts.length >= 2 ? `${parts[0]}:${parts[1]}` : timeStr;
  }

  onAvatarError(event: Event): void {
    const img = event.target as HTMLImageElement;
    if (img && !img.src.endsWith('/images/avatars/default.svg')) {
      img.src = '/images/avatars/default.svg';
    }
  }

  exportICS(session?: MentorshipSession): void {
    const s = session || this.selectedSession();
    if (!s) return;

    const summary = `ProMentor: ${s.topic} with ${s.menteeName}`;
    const description = `Mentorship session on ProMentor. Join call: ${s.roomUrl}`;
    const dtStart = (s.date ? s.date.replace(/-/g, '') : '20261020') + 'T140000Z';
    const dtEnd = (s.date ? s.date.replace(/-/g, '') : '20261020') + 'T144500Z';

    const icsContent = [
      'BEGIN:VCALENDAR',
      'VERSION:2.0',
      'PRODID:-//ProMentor//Mentorship Calendar//EN',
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
    a.download = `promentor-session-${s.id || 'invite'}.ics`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    window.URL.revokeObjectURL(url);
  }
}

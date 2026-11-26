import { Component, computed, signal, inject, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink, ActivatedRoute } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { MentorshipSession, SessionAgendaItem } from '@core/domain/models/session.model';

export type SessionTab = 'upcoming' | 'pending' | 'past' | 'cancelled';

@Component({
  selector: 'app-sessions',
  standalone: true,
  imports: [CommonModule, RouterLink, FormsModule],
  templateUrl: './sessions.component.html',
  styleUrl: './sessions.component.scss'
})
export class SessionsComponent implements OnInit {
  private readonly sessionRepo = inject(SessionRepository);
  private readonly route = inject(ActivatedRoute);

  readonly allSessions = signal<MentorshipSession[]>([]);
  readonly activeTab = signal<SessionTab>('upcoming');
  readonly activeCalendarMenuId = signal<string | null>(null);
  readonly activeOptionsMenuId = signal<string | null>(null);
  readonly selectedPrepSession = signal<MentorshipSession | null>(null);
  readonly sessionToCancel = signal<MentorshipSession | null>(null);
  readonly prepAgendaItems = signal<SessionAgendaItem[]>([]);
  readonly isSavingPrepAgenda = signal<boolean>(false);
  readonly prepAgendaSaveNotice = signal<boolean>(false);
  readonly newPrepAgendaTitle = signal<string>('');
  readonly newPrepAgendaDuration = signal<number>(10);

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

  ngOnInit(): void {
    this.route.queryParamMap.subscribe(params => {
      const tab = params.get('tab') as SessionTab;
      if (tab && ['upcoming', 'pending', 'past', 'cancelled'].includes(tab)) {
        this.activeTab.set(tab);
      }
    });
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
    this.activeCalendarMenuId.set(null);
    this.activeOptionsMenuId.set(null);
  }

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
    // Allow entry 15m before until session ends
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
    const start = this.getSessionDate(s);
    const end = this.getEndTime(s);
    const formatIcsDate = (d: Date) => d.toISOString().replace(/[-:]/g, '').split('.')[0] + 'Z';

    const icsData = [
      'BEGIN:VCALENDAR',
      'VERSION:2.0',
      'PRODID:-//ProMentor//Mentorship Session//EN',
      'CALSCALE:GREGORIAN',
      'METHOD:PUBLISH',
      'BEGIN:VEVENT',
      `UID:promentor-${s.id}@promentor.app`,
      `DTSTAMP:${formatIcsDate(new Date())}`,
      `DTSTART:${formatIcsDate(start)}`,
      `DTEND:${formatIcsDate(end)}`,
      `SUMMARY:${s.topic || 'Mentorship Strategy Session'} with ${s.mentorName}`,
      `DESCRIPTION:Mentorship session with ${s.mentorName} (${s.mentorTitle || 'Mentor'}).\\nMeeting Link: ${s.roomUrl || ''}`,
      `LOCATION:${s.roomUrl || 'ProMentor Video Room'}`,
      'STATUS:CONFIRMED',
      'END:VEVENT',
      'END:VCALENDAR'
    ].join('\r\n');

    const blob = new Blob([icsData], { type: 'text/calendar;charset=utf-8' });
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `session-${s.mentorName.replace(/\s+/g, '-').toLowerCase()}-${s.id.slice(0, 6)}.ics`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    window.URL.revokeObjectURL(url);
    this.activeCalendarMenuId.set(null);
  }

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
        this.closeCancelModal();
      },
      error: () => {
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
      }
    });
  }

  onImgError(event: Event): void {
    const img = event.target as HTMLImageElement;
    img.src = '/images/avatars/default.svg';
  }
}

import { Component, inject, OnInit, signal, computed } from '@angular/core';
import { Router } from '@angular/router';
import { CommonModule } from '@angular/common';
import { AppStore } from '@presentation/state/app.store';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { MentorshipSession } from '@core/domain/models/session.model';

@Component({
  selector: 'app-confirmed',
  standalone: true,
  imports: [CommonModule],
  templateUrl: './confirmed.component.html',
  styleUrl: './confirmed.component.scss'
})
export class ConfirmedComponent implements OnInit {
  private readonly router = inject(Router);
  private readonly store = inject(AppStore);
  private readonly sessionRepo = inject(SessionRepository);

  readonly user = this.store.currentUser;
  calendarAdded = false;
  readonly session = signal<MentorshipSession | null>(null);

  readonly mentorName = computed(() => {
    return this.session()?.mentorName || this.store.bookingIntent()?.mentorName || 'Executive Mentor';
  });

  readonly sessionTopic = computed(() => {
    return this.session()?.topic || this.store.bookingIntent()?.topic || 'Mentorship Strategy Session';
  });

  readonly sessionDateTime = computed(() => {
    const s = this.session();
    const bi = this.store.bookingIntent();
    const date = s?.date || bi?.date || 'Tomorrow';
    const time = s?.time || bi?.time || '2:00 PM';
    return `${date} · ${time} · 45 min · Video Call`;
  });

  ngOnInit(): void {
    const confirmed = this.store.confirmedSession();
    if (confirmed) {
      this.session.set(confirmed);
    } else {
      // Find latest session
      this.sessionRepo.getSessions().subscribe(list => {
        if (list && list.length > 0) {
          this.session.set(list[0]);
        }
      });
    }
  }

  onPrep(): void {
    const sid = this.session()?.id;
    if (sid) {
      this.router.navigate(['/mentee/session-room', sid]);
    } else {
      this.router.navigate(['/mentee/sessions']);
    }
  }

  onAddToCalendar(): void {
    const s = this.session();
    const title = `${this.mentorName()} — ${this.sessionTopic()} (ProMentor)`;
    const description = `ProMentor live video mentorship session with ${this.mentorName()}.\nJoin live video room: https://promentor.io/mentee/session-room`;

    // 1. Download real standard iCalendar (.ics) format
    const icsContent = [
      'BEGIN:VCALENDAR',
      'VERSION:2.0',
      'PRODID:-//ProMentor Platform//Mentorship Calendar//EN',
      'CALSCALE:GREGORIAN',
      'METHOD:PUBLISH',
      'BEGIN:VEVENT',
      `UID:${s?.id || 'promentor-' + Date.now()}@promentor.io`,
      `SUMMARY:${title}`,
      `DESCRIPTION:${description}`,
      `LOCATION:https://promentor.io/mentee/session-room`,
      `STATUS:CONFIRMED`,
      'END:VEVENT',
      'END:VCALENDAR'
    ].join('\r\n');

    const blob = new Blob([icsContent], { type: 'text/calendar;charset=utf-8' });
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `promentor-session-${s?.id || 'invite'}.ics`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    window.URL.revokeObjectURL(url);

    this.calendarAdded = true;
    setTimeout(() => {
      this.calendarAdded = false;
    }, 4000);
  }

  openGoogleCalendar(): void {
    const title = encodeURIComponent(`${this.mentorName()} — ${this.sessionTopic()} (ProMentor)`);
    const details = encodeURIComponent(`Mentorship Session on ProMentor.\nRoom: https://promentor.io/mentee/session-room`);
    const location = encodeURIComponent('https://promentor.io/mentee/session-room');
    const url = `https://calendar.google.com/calendar/render?action=TEMPLATE&text=${title}&details=${details}&location=${location}`;
    window.open(url, '_blank');
  }

  onBackToDashboard(): void {
    this.router.navigate(['/mentee/dashboard']);
  }
}

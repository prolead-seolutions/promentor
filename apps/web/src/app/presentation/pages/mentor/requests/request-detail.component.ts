import { Component, inject, OnInit, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, RouterLink, ActivatedRoute } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';
import { AppStore } from '@presentation/state/app.store';
import { SessionStatus } from '@core/domain/models/session.model';
import { environment } from '@env/environment';

@Component({
  selector: 'app-mentor-request-detail',
  standalone: true,
  imports: [CommonModule, RouterLink, FormsModule],
  templateUrl: './request-detail.component.html',
  styleUrl: './requests.component.scss'
})
export class MentorRequestDetailComponent implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly sessionRepo = inject(SessionRepository);
  private readonly mentorRepo = inject(MentorRepository);
  private readonly store = inject(AppStore);

  requestId = '';
  menteeName = signal<string>('Mentee');
  menteeRole = signal<string>('Platform Engineer');
  menteeCompany = signal<string>('Platform Mentee');
  menteeAvatar = signal<string>('');
  menteeBio = signal<string>('');
  menteeEmail = signal<string>('');
  sessionTopic = signal<string>('1:1 Mentorship Strategy Session');
  sessionNotes = signal<string>('');
  requestedTime = signal<string>('Upcoming Session');
  earnings = signal<string>('$76');
  fitScore = signal<number>(0);
  status = signal<'pending' | 'accepted' | 'declined'>('pending');
  sessionMeetingLink = signal<string>('');
  suggestedNotice = signal<boolean>(false);
  acceptedNotice = signal<boolean>(false);
  isSubmitting = signal<boolean>(false);

  // Reschedule / Suggest Time Modal State
  showRescheduleModal = signal<boolean>(false);
  rescheduleDate = '';
  rescheduleTime = '14:00';
  rescheduleReason = 'Proposing a slot with more dedicated preparation buffer.';
  rescheduleSubmitting = signal<boolean>(false);
  rescheduleError = signal<string>('');

  getInitials(name: string): string {
    if (!name) return 'M';
    const parts = name.trim().split(/\s+/);
    if (parts.length >= 2) {
      return (parts[0][0] + parts[1][0]).toUpperCase();
    }
    return name.slice(0, 2).toUpperCase();
  }

  onAvatarError(event: Event): void {
    const img = event.target as HTMLImageElement;
    img.src = '/images/avatars/default.svg';
  }

  ngOnInit(): void {
    // Default reschedule date to tomorrow
    const tomorrow = new Date();
    tomorrow.setDate(tomorrow.getDate() + 1);
    this.rescheduleDate = tomorrow.toISOString().split('T')[0];

    this.route.paramMap.subscribe(params => {
      const id = params.get('id');
      if (id) {
        this.requestId = id;
        this.sessionRepo.getSessionById(id).subscribe({
          next: (sess) => {
            if (sess) {
              this.menteeName.set(sess.menteeName || 'Mentee');
              this.menteeRole.set(sess.menteeTitle || 'Platform Engineer');
              this.menteeCompany.set(sess.menteeCompany || 'Platform Mentee');
              this.menteeAvatar.set(sess.menteeAvatar || '');
              this.menteeBio.set(sess.menteeBio || '');
              this.menteeEmail.set(sess.menteeEmail || '');
              this.sessionTopic.set(sess.topic || '1:1 Mentorship Strategy Session');
              this.sessionNotes.set(sess.notes || `Focusing on ${sess.topic || 'architecture and growth'}.`);
              this.requestedTime.set(`${sess.date || 'Scheduled'} · ${sess.time || 'TBD'}`);
              const price = sess.priceCents || (sess.price ? sess.price * 100 : 9500);
              this.earnings.set(`$${Math.round((price * 0.8) / 100)}`);
              if (sess.roomUrl || sess.meetingLink) {
                this.sessionMeetingLink.set((sess.roomUrl || sess.meetingLink || '').replace('localhost:4201', 'localhost:45731'));
              }
              const mentorId = sess.mentorId || this.store.currentUser()?.id;
              if (mentorId) {
                this.mentorRepo.getMentorById(mentorId).subscribe({
                  next: (m) => {
                    if (m?.matchScore !== undefined) this.fitScore.set(m.matchScore);
                  },
                  error: () => {}
                });
              }
              if (sess.status === 'pending' || sess.bookingStatus === 'pending_approval') {
                this.status.set('pending');
              } else if (sess.status === 'scheduled' || sess.status === 'confirmed' || sess.status === 'completed' || sess.bookingStatus === 'confirmed') {
                this.status.set('accepted');
              } else if (sess.status === 'cancelled' || sess.bookingStatus === 'rejected') {
                this.status.set('declined');
              }
            }
          },
          error: () => {}
        });
      }
    });
  }

  accept(): void {
    this.isSubmitting.set(true);
    this.sessionRepo.updateSessionStatus(this.requestId, 'scheduled' as SessionStatus).subscribe({
      next: (sess) => {
        this.status.set('accepted');
        this.acceptedNotice.set(true);
        if (sess?.roomUrl || sess?.meetingLink) {
          this.sessionMeetingLink.set((sess.roomUrl || sess.meetingLink || '').replace('localhost:4201', 'localhost:45731'));
        }
        this.isSubmitting.set(false);
      },
      error: () => {
        this.isSubmitting.set(false);
        this.rescheduleError.set('Could not accept this session request. Please try again.');
      }
    });
  }

  openProleadMeeting(): void {
    const meetBase = environment.proleadMeetUrl || 'https://meet.proleadsolutions.co';
    let link = this.sessionMeetingLink() || `${meetBase}/room/pro-sess-${this.requestId}`;
    if (environment.production) {
      link = link.replace(/https?:\/\/localhost:(?:4201|45731)/g, meetBase);
    } else {
      link = link.replace('localhost:4201', 'localhost:45731');
    }
    window.open(link, '_blank', 'noopener,noreferrer');
  }

  openRescheduleModal(): void {
    this.rescheduleError.set('');
    this.showRescheduleModal.set(true);
  }

  closeRescheduleModal(): void {
    this.showRescheduleModal.set(false);
  }

  submitReschedule(): void {
    if (!this.rescheduleDate || !this.rescheduleTime) {
      this.rescheduleError.set('Please select both a date and time slot.');
      return;
    }

    this.rescheduleSubmitting.set(true);
    this.rescheduleError.set('');

    const targetDate = `${this.rescheduleDate}T${this.rescheduleTime}:00Z`;

    this.sessionRepo.rescheduleSession(this.requestId, targetDate).subscribe({
      next: (res) => {
        this.rescheduleSubmitting.set(false);
        this.requestedTime.set(`${this.rescheduleDate} · ${this.rescheduleTime} (Proposed)`);
        this.closeRescheduleModal();
        this.suggestedNotice.set(true);
        setTimeout(() => this.suggestedNotice.set(false), 6000);
      },
      error: (err) => {
        this.rescheduleSubmitting.set(false);
        this.rescheduleError.set(err?.error?.error || 'Could not propose a new time. Please try again.');
      }
    });
  }

  decline(): void {
    this.isSubmitting.set(true);
    this.sessionRepo.updateSessionStatus(this.requestId, 'cancelled' as SessionStatus).subscribe({
      next: () => {
        this.status.set('declined');
        this.isSubmitting.set(false);
      },
      error: () => {
        this.isSubmitting.set(false);
        this.rescheduleError.set('Could not decline this session request. Please try again.');
      }
    });
  }
}

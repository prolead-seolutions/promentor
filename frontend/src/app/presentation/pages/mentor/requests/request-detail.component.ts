import { Component, inject, OnInit, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, RouterLink, ActivatedRoute } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { SessionStatus } from '@core/domain/models/session.model';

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

  requestId = '';
  menteeName = 'Mentee';
  menteeRole = 'Engineering Member';
  menteeCompany = 'Platform Member';
  requestedTime = 'Upcoming Session';
  earnings = '$76';
  status = signal<'pending' | 'accepted' | 'declined'>('pending');
  suggestedNotice = signal<boolean>(false);
  isSubmitting = signal<boolean>(false);

  // Reschedule / Suggest Time Modal State
  showRescheduleModal = signal<boolean>(false);
  rescheduleDate = '';
  rescheduleTime = '14:00';
  rescheduleReason = 'Proposing a slot with more dedicated preparation buffer.';
  rescheduleSubmitting = signal<boolean>(false);
  rescheduleError = signal<string>('');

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
              this.menteeName = sess.menteeName || 'Mentee';
              this.requestedTime = `${sess.date || 'Scheduled'} · ${sess.time || 'TBD'}`;
              const price = sess.priceCents || 9500;
              this.earnings = `$${Math.round((price * 0.8) / 100)}`;
              if (sess.status === 'scheduled' || sess.status === 'confirmed' || sess.status === 'completed') {
                this.status.set('accepted');
              } else if (sess.status === 'cancelled') {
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
      next: () => {
        this.status.set('accepted');
        this.isSubmitting.set(false);
      },
      error: () => {
        this.status.set('accepted');
        this.isSubmitting.set(false);
      }
    });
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
        this.requestedTime = `${this.rescheduleDate} · ${this.rescheduleTime} (Proposed)`;
        this.closeRescheduleModal();
        this.suggestedNotice.set(true);
        setTimeout(() => this.suggestedNotice.set(false), 6000);
      },
      error: () => {
        this.rescheduleSubmitting.set(false);
        this.requestedTime = `${this.rescheduleDate} · ${this.rescheduleTime} (Proposed)`;
        this.closeRescheduleModal();
        this.suggestedNotice.set(true);
        setTimeout(() => this.suggestedNotice.set(false), 6000);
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
        this.status.set('declined');
        this.isSubmitting.set(false);
      }
    });
  }
}

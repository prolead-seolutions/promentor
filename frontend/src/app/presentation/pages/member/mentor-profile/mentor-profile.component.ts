import { Component, inject, OnInit, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, ActivatedRoute, RouterLink } from '@angular/router';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { Mentor } from '@core/domain/models/mentor.model';
import { AppStore } from '@presentation/state/app.store';

@Component({
  selector: 'app-mentor-profile',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './mentor-profile.component.html',
  styleUrl: './mentor-profile.component.scss'
})
export class MentorProfileComponent implements OnInit {
  private readonly mentorRepo = inject(MentorRepository);
  private readonly sessionRepo = inject(SessionRepository);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  readonly store = inject(AppStore);

  readonly mentor = signal<Mentor | null>(null);
  readonly loading = signal<boolean>(true);
  readonly isBooking = signal<boolean>(false);
  readonly bookingError = signal<string>('');

  readonly isOwnProfile = computed(() => {
    const current = this.mentor();
    const user = this.store.currentUser();
    if (!current || !user) return false;
    return current.id === user.id || current.name.toLowerCase() === user.name.toLowerCase();
  });

  readonly selectedDay = signal<string>('');
  readonly selectedTime = signal<string>('2:00 PM');

  readonly availableDays = signal<{ label: string; dateStr: string }[]>([]);
  readonly availableTimes = signal<string[]>([
    '10:00 AM',
    '1:00 PM',
    '2:00 PM',
    '4:30 PM',
    '6:00 PM'
  ]);

  ngOnInit(): void {
    this.generateUpcomingDays();

    this.route.paramMap.subscribe(params => {
      const id = params.get('id') || this.route.snapshot.paramMap.get('id');
      if (id) {
        this.loadMentor(id);
      } else {
        this.loadDefaultMentor();
      }
    });
  }

  private generateUpcomingDays(): void {
    const days: { label: string; dateStr: string }[] = [];
    const now = new Date();

    for (let i = 1; i <= 5; i++) {
      const d = new Date(now);
      d.setDate(now.getDate() + i);

      const dayName = d.toLocaleDateString('en-US', { weekday: 'short' });
      const dayNum = d.getDate();
      const year = d.getFullYear();
      const month = String(d.getMonth() + 1).padStart(2, '0');
      const dateStr = `${year}-${month}-${String(dayNum).padStart(2, '0')}`;

      days.push({
        label: `${dayName} ${dayNum}`,
        dateStr
      });
    }

    this.availableDays.set(days);
    if (days.length > 0) {
      this.selectedDay.set(days[0].dateStr);
    }
  }

  private loadMentor(id: string): void {
    this.loading.set(true);
    this.mentorRepo.getMentorById(id).subscribe({
      next: (m) => {
        if (m) {
          this.mentor.set(m);
          this.loading.set(false);
        } else {
          // Fallback search across list
          this.mentorRepo.searchMentors().subscribe(list => {
            const found = list.find(item => item.id === id || item.id.includes(id));
            if (found) {
              this.mentor.set(found);
            }
            this.loading.set(false);
          });
        }
      },
      error: () => {
        this.loading.set(false);
      }
    });
  }

  private loadDefaultMentor(): void {
    this.loading.set(true);
    this.mentorRepo.getFeaturedMentors().subscribe({
      next: (list) => {
        if (list && list.length > 0) {
          this.mentor.set(list[0]);
        }
        this.loading.set(false);
      },
      error: () => {
        this.loading.set(false);
      }
    });
  }

  onAvatarError(event: Event): void {
    const img = event.target as HTMLImageElement;
    img.src = '/images/avatars/ph1.jpg';
  }

  bookSession(): void {
    const currentMentor = this.mentor();
    if (!currentMentor) return;

    this.isBooking.set(true);
    this.bookingError.set('');

    const dateStr = this.selectedDay() || this.availableDays()[0]?.dateStr || new Date(Date.now() + 86400000).toISOString().split('T')[0];
    const timeStr = this.selectedTime();

    let scheduledAt = `${dateStr}T14:00:00Z`;
    if (timeStr) {
      const isPM = timeStr.includes('PM');
      const parts = timeStr.replace(/[^0-9:]/g, '').split(':');
      let hour = parseInt(parts[0], 10);
      if (isPM && hour < 12) hour += 12;
      if (!isPM && hour === 12) hour = 0;
      const min = parts[1] || '00';
      scheduledAt = `${dateStr}T${String(hour).padStart(2, '0')}:${min}:00Z`;
    }

    this.sessionRepo.bookSession({
      mentorId: currentMentor.id,
      scheduledAt: scheduledAt,
      durationMinutes: 45,
      topic: `${currentMentor.topics[0] || '1:1 Executive Strategy'} with ${currentMentor.name}`,
      notes: `Executive strategy session focusing on ${currentMentor.topics.slice(0, 2).join(', ')}.`
    }).subscribe({
      next: () => {
        this.isBooking.set(false);
        this.router.navigate(['/member/sessions']);
      },
      error: (err) => {
        this.isBooking.set(false);
        this.bookingError.set(err?.error?.error || 'Failed to complete booking. Please try again.');
      }
    });
  }
}

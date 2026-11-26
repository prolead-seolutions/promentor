import { Component, inject, OnInit, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, ActivatedRoute, RouterLink } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { Mentor } from '@core/domain/models/mentor.model';
import { MentorAvailabilitySlot, SessionAgendaItem } from '@core/domain/models/session.model';
import { AppStore } from '@presentation/state/app.store';

@Component({
  selector: 'app-mentor-profile',
  standalone: true,
  imports: [CommonModule, RouterLink, FormsModule],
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
  readonly bookingTopic = signal<string>('');
  readonly bookingNotes = signal<string>('');
  readonly agendaItems = signal<{ title: string; durationMinutes: number }[]>([]);
  readonly newAgendaTitle = signal<string>('');

  readonly isOwnProfile = computed(() => {
    const current = this.mentor();
    const user = this.store.currentUser();
    if (!current || !user) return false;
    return current.id === user.id || current.name.toLowerCase() === user.name.toLowerCase();
  });

  readonly mentorAvailability = signal<MentorAvailabilitySlot[]>([]);
  readonly selectedDay = signal<string>('');
  readonly selectedTime = signal<string>('');
  readonly availableDays = signal<{ label: string; dateStr: string; dayOfWeek: number }[]>([]);
  readonly availableTimes = signal<string[]>([]);

  ngOnInit(): void {
    this.route.paramMap.subscribe(params => {
      const id = params.get('id') || this.route.snapshot.paramMap.get('id');
      if (id) {
        this.loadMentor(id);
      } else {
        this.loadDefaultMentor();
      }
    });
  }

  private loadMentor(id: string): void {
    this.loading.set(true);
    this.mentorRepo.getMentorById(id).subscribe({
      next: (m) => {
        if (m) {
          this.mentor.set(m);
          this.initBookingFields(m);
          this.loadAvailability(m.id);
          this.loading.set(false);
        } else {
          // Fallback search across list
          this.mentorRepo.searchMentors().subscribe(list => {
            const found = list.find(item => item.id === id || item.id.includes(id));
            if (found) {
              this.mentor.set(found);
              this.initBookingFields(found);
              this.loadAvailability(found.id);
            } else {
              this.populateAvailableDaysAndTimes([]);
            }
            this.loading.set(false);
          });
        }
      },
      error: () => {
        this.populateAvailableDaysAndTimes([]);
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
          this.initBookingFields(list[0]);
          this.loadAvailability(list[0].id);
        } else {
          this.populateAvailableDaysAndTimes([]);
        }
        this.loading.set(false);
      },
      error: () => {
        this.populateAvailableDaysAndTimes([]);
        this.loading.set(false);
      }
    });
  }

  private loadAvailability(mentorId: string): void {
    this.sessionRepo.getAvailability(mentorId).subscribe({
      next: (slots) => {
        this.mentorAvailability.set(slots || []);
        this.populateAvailableDaysAndTimes(slots || []);
      },
      error: () => {
        this.populateAvailableDaysAndTimes([]);
      }
    });
  }

  private populateAvailableDaysAndTimes(slots: MentorAvailabilitySlot[]): void {
    const days: { label: string; dateStr: string; dayOfWeek: number }[] = [];
    const now = new Date();

    if (slots && slots.length > 0) {
      const activeDays = new Set<number>(slots.map(s => s.dayOfWeek));

      // Scan next 28 days for days of week where mentor has published open slots
      for (let i = 1; i <= 28 && days.length < 7; i++) {
        const d = new Date(now);
        d.setDate(now.getDate() + i);

        const dayOfWeek = d.getDay();
        if (activeDays.has(dayOfWeek)) {
          const dayName = d.toLocaleDateString('en-US', { weekday: 'short' });
          const dayNum = d.getDate();
          const year = d.getFullYear();
          const month = String(d.getMonth() + 1).padStart(2, '0');
          const dateStr = `${year}-${month}-${String(dayNum).padStart(2, '0')}`;

          days.push({
            label: `${dayName} ${dayNum}`,
            dateStr,
            dayOfWeek
          });
        }
      }
    }

    this.availableDays.set(days);

    if (days.length > 0) {
      this.selectedDay.set(days[0].dateStr);
      this.updateTimesForSelectedDate(days[0].dateStr, slots);
    } else {
      this.selectedDay.set('');
      this.availableTimes.set([]);
      this.selectedTime.set('');
    }
  }

  onSelectDay(dateStr: string): void {
    this.selectedDay.set(dateStr);
    this.updateTimesForSelectedDate(dateStr, this.mentorAvailability());
  }

  private updateTimesForSelectedDate(dateStr: string, slots: MentorAvailabilitySlot[]): void {
    if (!dateStr || !slots || slots.length === 0) {
      this.availableTimes.set([]);
      this.selectedTime.set('');
      return;
    }

    const [year, month, day] = dateStr.split('-').map(Number);
    const dateObj = new Date(year, month - 1, day);
    const targetDayOfWeek = dateObj.getDay();

    const daySlots = slots.filter(s => s.dayOfWeek === targetDayOfWeek);
    const times = this.generateSlotsFromRanges(daySlots);
    this.availableTimes.set(times);
    if (times.length > 0) {
      this.selectedTime.set(times[0]);
    } else {
      this.selectedTime.set('');
    }
  }

  private generateSlotsFromRanges(slots: { startTime: string; endTime: string }[]): string[] {
    const result: string[] = [];
    const parseToMinutes = (timeStr: string): number => {
      if (!timeStr) return 0;
      const parts = timeStr.trim().split(':');
      const h = parseInt(parts[0], 10) || 0;
      const m = parseInt(parts[1], 10) || 0;
      return h * 60 + m;
    };

    const formatMinutesTo12h = (totalMins: number): string => {
      let h = Math.floor(totalMins / 60);
      const m = totalMins % 60;
      const isPM = h >= 12;
      if (h > 12) h -= 12;
      if (h === 0) h = 12;
      const mStr = String(m).padStart(2, '0');
      return `${h}:${mStr} ${isPM ? 'PM' : 'AM'}`;
    };

    for (const slot of slots) {
      const startMins = parseToMinutes(slot.startTime);
      const endMins = parseToMinutes(slot.endTime);
      for (let current = startMins; current + 45 <= endMins; current += 60) {
        result.push(formatMinutesTo12h(current));
      }
      if (result.length === 0 && endMins >= startMins + 30) {
        result.push(formatMinutesTo12h(startMins));
      }
    }

    return Array.from(new Set(result));
  }

  private initBookingFields(m: Mentor): void {
    if (!this.bookingTopic()) {
      this.bookingTopic.set(`${m.topics[0] || '1:1 Executive Strategy'} with ${m.name}`);
    }
    if (!this.bookingNotes()) {
      this.bookingNotes.set(`Executive strategy session focusing on ${m.topics.slice(0, 2).join(', ')}.`);
    }
    if (this.agendaItems().length === 0) {
      this.agendaItems.set([
        { title: 'Warm-up & Context Alignment', durationMinutes: 5 },
        { title: `Deep Dive on ${m.topics[0] || 'Core Architecture & Strategy'}`, durationMinutes: 25 },
        { title: 'Strategic Feedback & Recommendations', durationMinutes: 10 },
        { title: 'Action Plan & Next Sprint Deliverables', durationMinutes: 5 }
      ]);
    }
  }

  addBookingAgendaItem(): void {
    const title = this.newAgendaTitle().trim();
    if (!title) return;
    this.agendaItems.update(list => [...list, { title, durationMinutes: 10 }]);
    this.newAgendaTitle.set('');
  }

  removeBookingAgendaItem(index: number): void {
    this.agendaItems.update(list => list.filter((_, i) => i !== index));
  }

  onAvatarError(event: Event): void {
    const img = event.target as HTMLImageElement;
    img.src = '/images/avatars/default.svg';
  }

  bookSession(): void {
    const currentMentor = this.mentor();
    if (!currentMentor || !this.selectedDay() || !this.selectedTime()) return;

    this.isBooking.set(true);
    this.bookingError.set('');

    const dateStr = this.selectedDay();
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

    const topic = this.bookingTopic().trim() || `${currentMentor.topics[0] || '1:1 Executive Strategy'} with ${currentMentor.name}`;
    const notes = this.bookingNotes().trim() || `Executive strategy session focusing on ${currentMentor.topics.slice(0, 2).join(', ')}.`;
    const agendaList = this.agendaItems();

    this.sessionRepo.bookSession({
      mentorId: currentMentor.id,
      scheduledAt: scheduledAt,
      durationMinutes: 45,
      topic: topic,
      notes: notes
    }).subscribe({
      next: (sess) => {
        if (sess?.id && agendaList.length > 0) {
          const itemsToSave: SessionAgendaItem[] = agendaList.map((item, idx) => ({
            id: 'ag_' + (idx + 1),
            title: item.title,
            durationMinutes: item.durationMinutes,
            completed: false
          }));
          this.sessionRepo.saveAgenda(sess.id, itemsToSave).subscribe({
            next: () => {
              this.isBooking.set(false);
              this.router.navigate(['/member/sessions'], { queryParams: { tab: 'pending' } });
            },
            error: () => {
              this.isBooking.set(false);
              this.router.navigate(['/member/sessions'], { queryParams: { tab: 'pending' } });
            }
          });
        } else {
          this.isBooking.set(false);
          this.router.navigate(['/member/sessions'], { queryParams: { tab: 'pending' } });
        }
      },
      error: (err) => {
        this.isBooking.set(false);
        this.bookingError.set(err?.error?.error || 'Failed to complete booking. Please try again.');
      }
    });
  }
}

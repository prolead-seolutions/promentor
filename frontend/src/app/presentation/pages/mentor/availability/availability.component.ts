import { Component, inject, OnInit, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { forkJoin, of } from 'rxjs';
import { catchError } from 'rxjs/operators';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';
import { ApiClient } from '@core/infrastructure/api/api-client.service';

export interface DaySchedule {
  name: string;
  dayIndex: number;
  active: boolean;
  times: string[];
}

@Component({
  selector: 'app-mentor-availability',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './availability.component.html',
  styleUrl: './availability.component.scss'
})
export class MentorAvailabilityComponent implements OnInit {
  private readonly mentorRepo = inject(MentorRepository);
  private readonly api = inject(ApiClient);

  // All state properties converted to Signals for instant reactive UI updates
  openToRequests = signal<boolean>(true);
  savedNotice = signal<boolean>(false);
  errorMessage = signal<string>('');
  saving = signal<boolean>(false);
  activeSlotModalDay = signal<DaySchedule | null>(null);
  newSlotStart = signal<string>('17:00');
  newSlotEnd = signal<string>('18:00');

  minNoticeHours = signal<number>(24);
  bookingWindowWeeks = signal<number>(4);
  maxPerDay = signal<number>(3);

  readonly noticeOptions = [
    { label: '2 hours', value: 2 },
    { label: '6 hours', value: 6 },
    { label: '12 hours', value: 12 },
    { label: '24 hours', value: 24 },
    { label: '48 hours', value: 48 }
  ];

  readonly windowOptions = [
    { label: '1 week out', value: 1 },
    { label: '2 weeks out', value: 2 },
    { label: '4 weeks out', value: 4 },
    { label: '8 weeks out', value: 8 }
  ];

  readonly maxPerDayOptions = [1, 2, 3, 4, 5, 8];

  weekDays = signal<DaySchedule[]>([
    { name: 'Sun', dayIndex: 0, active: false, times: [] },
    { name: 'Mon', dayIndex: 1, active: false, times: [] },
    { name: 'Tue', dayIndex: 2, active: false, times: [] },
    { name: 'Wed', dayIndex: 3, active: false, times: [] },
    { name: 'Thu', dayIndex: 4, active: false, times: [] },
    { name: 'Fri', dayIndex: 5, active: false, times: [] },
    { name: 'Sat', dayIndex: 6, active: false, times: [] }
  ]);

  ngOnInit(): void {
    // 1. Restore local preferences
    const savedNotice = localStorage.getItem('pm_avail_minNotice');
    if (savedNotice) this.minNoticeHours.set(parseInt(savedNotice, 10));

    const savedWindow = localStorage.getItem('pm_avail_bookingWindow');
    if (savedWindow) this.bookingWindowWeeks.set(parseInt(savedWindow, 10));

    const savedMax = localStorage.getItem('pm_avail_maxPerDay');
    if (savedMax) this.maxPerDay.set(parseInt(savedMax, 10));

    // 2. Load active slots from backend
    this.api.get<any[]>('/sessions/availability').subscribe({
      next: (slots) => {
        const slotList = Array.isArray(slots) ? slots : [];
        this.weekDays.update(days =>
          days.map(d => {
            const daySlots = slotList.filter(s => s.day_of_week === d.dayIndex || s.dayOfWeek === d.dayIndex);
            if (daySlots.length > 0) {
              return {
                ...d,
                active: true,
                times: daySlots.map(s => {
                  const st = s.start_time || s.startTime;
                  const et = s.end_time || s.endTime;
                  return st && et ? `${st} - ${et}` : (st || '17:00 - 18:00');
                })
              };
            }
            return {
              ...d,
              active: false,
              times: []
            };
          })
        );
      },
      error: (err) => {
        this.errorMessage.set(err?.error?.message || 'Could not load existing availability slots.');
      }
    });

    // 3. Load mentor profile acceptance state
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

  formatSlotDisplay(timeStr: string): string {
    if (!timeStr) return '';
    const parts = timeStr.split('-').map(s => s.trim());
    if (parts.length === 2 && parts[0] && parts[1]) {
      return `${this.to12h(parts[0])} - ${this.to12h(parts[1])}`;
    }
    return this.to12h(timeStr);
  }

  private to12h(time: string): string {
    if (!time) return '';
    const clean = time.trim();
    if (clean.includes('AM') || clean.includes('PM')) return clean;
    const [hStr, mStr] = clean.split(':');
    let h = parseInt(hStr, 10);
    if (isNaN(h)) return time;
    const m = mStr ? mStr.substring(0, 2) : '00';
    const ampm = h >= 12 ? 'PM' : 'AM';
    h = h % 12;
    if (h === 0) h = 12;
    return `${h}:${m} ${ampm}`;
  }

  private to24h(timeStr: string): string {
    if (!timeStr) return '';
    const clean = timeStr.trim().toUpperCase();
    const isPM = clean.includes('PM');
    const isAM = clean.includes('AM');
    const parts = clean.replace(/[^0-9:]/g, '').split(':');
    let h = parseInt(parts[0], 10) || 0;
    const m = parts[1] ? parts[1].padStart(2, '0') : '00';
    if (isPM && h < 12) h += 12;
    if (isAM && h === 12) h = 0;
    return `${String(h).padStart(2, '0')}:${m}`;
  }

  toggleDay(day: DaySchedule): void {
    this.weekDays.update(days =>
      days.map(d => {
        if (d.dayIndex !== day.dayIndex) return d;
        const nextActive = !d.active;
        return {
          ...d,
          active: nextActive,
          times: nextActive && d.times.length === 0 ? ['17:00 - 18:00'] : d.times
        };
      })
    );
  }

  openAddSlotModal(day: DaySchedule): void {
    this.activeSlotModalDay.set(day);
    this.newSlotStart.set('17:00');
    this.newSlotEnd.set('18:00');
  }

  closeAddSlotModal(): void {
    this.activeSlotModalDay.set(null);
  }

  confirmAddSlot(): void {
    const day = this.activeSlotModalDay();
    if (!day) return;
    const start = this.newSlotStart();
    const end = this.newSlotEnd();
    if (start >= end) {
      this.errorMessage.set('Start time must be before end time.');
      return;
    }
    const slotStr = `${start} - ${end}`;
    this.weekDays.update(days =>
      days.map(d => {
        if (d.dayIndex !== day.dayIndex) return d;
        return {
          ...d,
          times: d.times.includes(slotStr) ? d.times : [...d.times, slotStr]
        };
      })
    );
    this.closeAddSlotModal();
  }

  removeSlot(day: DaySchedule, timeIndex: number): void {
    this.weekDays.update(days =>
      days.map(d => {
        if (d.dayIndex !== day.dayIndex) return d;
        const newTimes = d.times.filter((_, idx) => idx !== timeIndex);
        return {
          ...d,
          times: newTimes,
          active: newTimes.length > 0
        };
      })
    );
  }

  saveAvailability(): void {
    this.saving.set(true);
    this.savedNotice.set(false);
    this.errorMessage.set('');

    const noticeHours = this.minNoticeHours();
    const windowWeeks = this.bookingWindowWeeks();
    const maxDay = this.maxPerDay();
    const accepting = this.openToRequests();

    // 1. Cache to local storage
    localStorage.setItem('pm_avail_minNotice', noticeHours.toString());
    localStorage.setItem('pm_avail_bookingWindow', windowWeeks.toString());
    localStorage.setItem('pm_avail_maxPerDay', maxDay.toString());

    // 2. Save profile accepting mentees status (with silent fallback to PUT)
    this.api.patch('/users/me/settings', { is_accepting_mentees: accepting }).pipe(
      catchError(() => this.api.put('/users/me/profile', { is_accepting_mentees: accepting })),
      catchError(() => of(null))
    ).subscribe();

    // 3. Save cancellation policy notice hours
    this.api.post('/sessions/cancellation-policy', {
      notice_hours: noticeHours,
      refund_percentage: 100
    }).pipe(
      catchError(() => of(null))
    ).subscribe();

    // 4. Persist all 7 days with multi-slot support
    const allDays = this.weekDays();
    const saveObservables = allDays.map(d => {
      if (d.active && d.times.length > 0) {
        const slots = d.times.map(t => {
          const parts = t.split('-').map(s => s.trim());
          return {
            start_time: this.to24h(parts[0]) || '17:00',
            end_time: this.to24h(parts[1]) || '18:00'
          };
        }).filter(s => s.start_time < s.end_time);

        if (slots.length > 0) {
          return this.api.post('/sessions/availability', {
            day_of_week: d.dayIndex,
            start_time: slots[0].start_time,
            end_time: slots[0].end_time,
            slots: slots,
            active: true
          });
        }
      }
      return this.api.post('/sessions/availability', {
        day_of_week: d.dayIndex,
        active: false
      });
    });

    forkJoin(saveObservables).subscribe({
      next: () => {
        this.saving.set(false);
        this.savedNotice.set(true);
        setTimeout(() => this.savedNotice.set(false), 3500);
      },
      error: (err) => {
        this.saving.set(false);
        this.errorMessage.set(err?.error?.error || err?.error?.message || 'Failed to save availability to database.');
      }
    });
  }
}

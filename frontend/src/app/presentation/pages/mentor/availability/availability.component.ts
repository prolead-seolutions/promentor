import { Component, inject, OnInit, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ApiClient } from '@core/infrastructure/api/api-client.service';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { AvailabilityOverride } from '@core/domain/models/session.model';

export interface DaySchedule {
  name: string;
  fullName: string;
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
  private readonly api = inject(ApiClient);
  private readonly sessionRepo = inject(SessionRepository);

  // Active navigation tab
  activeTab = signal<'weekly' | 'overrides' | 'governance'>('weekly');

  // Hero & global status
  openToRequests = signal<boolean>(true);
  loading = signal<boolean>(true);
  saving = signal<boolean>(false);
  savedNotice = signal<boolean>(false);
  errorMessage = signal<string>('');

  // Weekly hours matrix
  weekDays = signal<DaySchedule[]>([
    { name: 'Sun', fullName: 'Sunday', dayIndex: 0, active: false, times: [] },
    { name: 'Mon', fullName: 'Monday', dayIndex: 1, active: true, times: ['09:00 - 17:00'] },
    { name: 'Tue', fullName: 'Tuesday', dayIndex: 2, active: true, times: ['09:00 - 17:00'] },
    { name: 'Wed', fullName: 'Wednesday', dayIndex: 3, active: true, times: ['09:00 - 17:00'] },
    { name: 'Thu', fullName: 'Thursday', dayIndex: 4, active: true, times: ['09:00 - 17:00'] },
    { name: 'Fri', fullName: 'Friday', dayIndex: 5, active: true, times: ['09:00 - 17:00'] },
    { name: 'Sat', fullName: 'Saturday', dayIndex: 6, active: false, times: [] }
  ]);

  // Modal: Add Slot
  activeSlotModalDay = signal<DaySchedule | null>(null);
  newSlotStart = signal<string>('09:00');
  newSlotEnd = signal<string>('17:00');

  // Governance & Policy State
  timezone = signal<string>('UTC');
  bufferMinutes = signal<number>(15);
  minNoticeHours = signal<number>(24);
  bookingWindowWeeks = signal<number>(4);
  maxPerDay = signal<number>(3);

  // Date Overrides & Blackout Periods
  overrides = signal<AvailabilityOverride[]>([]);
  showOverrideModal = signal<boolean>(false);
  overrideSubmitting = signal<boolean>(false);
  newOverrideDate = signal<string>('');
  newOverrideUnavailable = signal<boolean>(true);
  newOverrideStart = signal<string>('09:00');
  newOverrideEnd = signal<string>('17:00');
  newOverrideReason = signal<string>('Out of Office / Vacation');

  // Computed metrics
  activeDaysCount = computed(() => this.weekDays().filter(d => d.active).length);
  totalWeeklyHours = computed(() => {
    let totalMins = 0;
    for (const day of this.weekDays()) {
      if (!day.active) continue;
      for (const t of day.times) {
        const parts = t.split('-').map(p => p.trim());
        if (parts.length === 2) {
          const s = this.parseMinutes(parts[0]);
          const e = this.parseMinutes(parts[1]);
          if (e > s) totalMins += (e - s);
        }
      }
    }
    return Math.round(totalMins / 60);
  });

  readonly timezoneOptions = [
    { label: 'UTC (Coordinated Universal Time)', value: 'UTC' },
    { label: 'Africa/Accra (GMT +0)', value: 'Africa/Accra' },
    { label: 'Africa/Lagos (WAT +1)', value: 'Africa/Lagos' },
    { label: 'Africa/Nairobi (EAT +3)', value: 'Africa/Nairobi' },
    { label: 'Africa/Johannesburg (SAST +2)', value: 'Africa/Johannesburg' },
    { label: 'Europe/London (GMT/BST)', value: 'Europe/London' },
    { label: 'Europe/Paris (CET +1)', value: 'Europe/Paris' },
    { label: 'Europe/Berlin (CET +1)', value: 'Europe/Berlin' },
    { label: 'America/New_York (EST/EDT -5/-4)', value: 'America/New_York' },
    { label: 'America/Chicago (CST/CDT -6/-5)', value: 'America/Chicago' },
    { label: 'America/Denver (MST/MDT -7/-6)', value: 'America/Denver' },
    { label: 'America/Los_Angeles (PST/PDT -8/-7)', value: 'America/Los_Angeles' },
    { label: 'America/Toronto (EST/EDT)', value: 'America/Toronto' },
    { label: 'Asia/Dubai (GST +4)', value: 'Asia/Dubai' },
    { label: 'Asia/Kolkata (IST +5:30)', value: 'Asia/Kolkata' },
    { label: 'Asia/Singapore (SGT +8)', value: 'Asia/Singapore' },
    { label: 'Asia/Tokyo (JST +9)', value: 'Asia/Tokyo' },
    { label: 'Australia/Sydney (AEST +10)', value: 'Australia/Sydney' }
  ];

  readonly bufferOptions = [
    { label: 'No buffer (0 mins)', value: 0 },
    { label: '10 minutes buffer', value: 10 },
    { label: '15 minutes buffer', value: 15 },
    { label: '30 minutes buffer', value: 30 },
    { label: '45 minutes buffer', value: 45 }
  ];

  readonly noticeOptions = [
    { label: '2 hours notice', value: 2 },
    { label: '6 hours notice', value: 6 },
    { label: '12 hours notice', value: 12 },
    { label: '24 hours notice', value: 24 },
    { label: '48 hours notice', value: 48 }
  ];

  readonly windowOptions = [
    { label: '1 week out', value: 1 },
    { label: '2 weeks out', value: 2 },
    { label: '4 weeks out', value: 4 },
    { label: '8 weeks out', value: 8 },
    { label: '12 weeks out', value: 12 }
  ];

  readonly maxPerDayOptions = [1, 2, 3, 4, 5, 6, 8];

  ngOnInit(): void {
    // Detect browser timezone as initial fallback
    try {
      const detected = Intl.DateTimeFormat().resolvedOptions().timeZone;
      if (detected) this.timezone.set(detected);
    } catch {}

    this.loadFullAvailability();
  }

  loadFullAvailability(): void {
    this.loading.set(true);
    this.errorMessage.set('');

    this.api.get<any>('/mentor/availability?full=true').subscribe({
      next: (res) => {
        this.loading.set(false);
        if (!res) return;

        // 1. Process settings
        if (res.settings) {
          if (res.settings.timezone) this.timezone.set(res.settings.timezone);
          if (res.settings.min_notice_hours) this.minNoticeHours.set(res.settings.min_notice_hours);
          if (res.settings.booking_window_weeks) this.bookingWindowWeeks.set(res.settings.booking_window_weeks);
          if (res.settings.max_per_day) this.maxPerDay.set(res.settings.max_per_day);
          if (res.settings.buffer_minutes !== undefined) this.bufferMinutes.set(res.settings.buffer_minutes);
          if (res.settings.is_accepting_mentees !== undefined) this.openToRequests.set(res.settings.is_accepting_mentees);
        }

        // 2. Process schedule or raw slots
        if (res.schedule && Array.isArray(res.schedule)) {
          this.weekDays.update(days =>
            days.map(d => {
              const matched = res.schedule.find((s: any) => s.day_of_week === d.dayIndex);
              if (matched && matched.active && Array.isArray(matched.slots) && matched.slots.length > 0) {
                return {
                  ...d,
                  active: true,
                  times: matched.slots.map((sl: any) => `${sl.start_time || sl.startTime} - ${sl.end_time || sl.endTime}`)
                };
              }
              return { ...d, active: false, times: [] };
            })
          );
        } else if (res.slots && Array.isArray(res.slots)) {
          this.applyRawSlots(res.slots);
        } else if (Array.isArray(res)) {
          this.applyRawSlots(res);
        }

        // 3. Process date overrides
        if (res.overrides && Array.isArray(res.overrides)) {
          this.overrides.set(res.overrides);
        }
      },
      error: (err) => {
        this.loading.set(false);
        this.errorMessage.set(err?.error?.message || 'Could not load existing availability settings.');
      }
    });

    // Also fetch profile for is_accepting_mentees verification
    this.api.get<any>('/users/me/profile').subscribe({
      next: (res) => {
        const prof = res?.data ?? res;
        if (prof?.is_accepting_mentees !== undefined) {
          this.openToRequests.set(prof.is_accepting_mentees);
        }
      },
      error: () => {}
    });

    // Fetch overrides list directly as backup
    this.api.get<any[]>('/mentor/availability/overrides').subscribe({
      next: (list) => {
        if (Array.isArray(list)) {
          this.overrides.set(list);
        }
      },
      error: () => {}
    });
  }

  private applyRawSlots(slots: any[]): void {
    this.weekDays.update(days =>
      days.map(d => {
        const daySlots = slots.filter(s => s.day_of_week === d.dayIndex || s.dayOfWeek === d.dayIndex);
        if (daySlots.length > 0) {
          return {
            ...d,
            active: true,
            times: daySlots.map(s => {
              const st = s.start_time || s.startTime || '09:00';
              const et = s.end_time || s.endTime || '17:00';
              return `${st} - ${et}`;
            })
          };
        }
        return { ...d, active: false, times: [] };
      })
    );
  }

  // --- Week Matrix Interactions ---
  toggleDay(day: DaySchedule): void {
    this.weekDays.update(days =>
      days.map(d => {
        if (d.dayIndex !== day.dayIndex) return d;
        const nextActive = !d.active;
        return {
          ...d,
          active: nextActive,
          times: nextActive && d.times.length === 0 ? ['09:00 - 17:00'] : d.times
        };
      })
    );
  }

  openAddSlotModal(day: DaySchedule): void {
    this.activeSlotModalDay.set(day);
    this.newSlotStart.set('09:00');
    this.newSlotEnd.set('17:00');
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
          active: true,
          times: d.times.includes(slotStr) ? d.times : [...d.times, slotStr].sort()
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

  copyDayToWeekdays(source: DaySchedule): void {
    if (!source.times || source.times.length === 0) return;
    this.weekDays.update(days =>
      days.map(d => {
        // Monday through Friday (1 to 5)
        if (d.dayIndex >= 1 && d.dayIndex <= 5) {
          return {
            ...d,
            active: true,
            times: [...source.times]
          };
        }
        return d;
      })
    );
    this.showToastNotification(`Copied ${source.fullName} hours to all weekdays (Mon–Fri).`);
  }

  copyDayToAll(source: DaySchedule): void {
    if (!source.times || source.times.length === 0) return;
    this.weekDays.update(days =>
      days.map(d => ({
        ...d,
        active: true,
        times: [...source.times]
      }))
    );
    this.showToastNotification(`Applied ${source.fullName} hours to all 7 days.`);
  }

  // --- Presets ---
  applyPreset(type: 'standard' | 'morning' | 'evening' | 'clear'): void {
    this.weekDays.update(days =>
      days.map(d => {
        switch (type) {
          case 'standard':
            // Mon-Fri 9AM-5PM, Sat-Sun closed
            if (d.dayIndex >= 1 && d.dayIndex <= 5) {
              return { ...d, active: true, times: ['09:00 - 17:00'] };
            }
            return { ...d, active: false, times: [] };

          case 'morning':
            // Mon-Fri 8AM-12PM
            if (d.dayIndex >= 1 && d.dayIndex <= 5) {
              return { ...d, active: true, times: ['08:00 - 12:00'] };
            }
            return { ...d, active: false, times: [] };

          case 'evening':
            // Mon-Thu 5PM-8PM
            if (d.dayIndex >= 1 && d.dayIndex <= 4) {
              return { ...d, active: true, times: ['17:00 - 20:00'] };
            }
            return { ...d, active: false, times: [] };

          case 'clear':
            return { ...d, active: false, times: [] };

          default:
            return d;
        }
      })
    );
    const presetNames: Record<string, string> = {
      standard: 'Standard 9 AM – 5 PM (Mon–Fri)',
      morning: 'Morning Focus 8 AM – 12 PM (Mon–Fri)',
      evening: 'Evening Strategy 5 PM – 8 PM (Mon–Thu)',
      clear: 'All hours cleared'
    };
    this.showToastNotification(`Applied schedule preset: ${presetNames[type]}`);
  }

  // --- Overrides (Blackout / Vacation) ---
  openAddOverrideModal(): void {
    const tomorrow = new Date();
    tomorrow.setDate(tomorrow.getDate() + 1);
    this.newOverrideDate.set(tomorrow.toISOString().split('T')[0]);
    this.newOverrideUnavailable.set(true);
    this.newOverrideStart.set('09:00');
    this.newOverrideEnd.set('17:00');
    this.newOverrideReason.set('Vacation / Out of Office');
    this.showOverrideModal.set(true);
  }

  closeAddOverrideModal(): void {
    this.showOverrideModal.set(false);
  }

  confirmAddOverride(): void {
    const date = this.newOverrideDate();
    if (!date) {
      this.errorMessage.set('Please select a date.');
      return;
    }
    const isUnavail = this.newOverrideUnavailable();
    const start = isUnavail ? '' : this.newOverrideStart();
    const end = isUnavail ? '' : this.newOverrideEnd();
    if (!isUnavail && start >= end) {
      this.errorMessage.set('Start time must be before end time.');
      return;
    }

    this.overrideSubmitting.set(true);
    const payload = {
      date,
      is_unavailable: isUnavail,
      start_time: start,
      end_time: end,
      reason: this.newOverrideReason() || 'Scheduled absence'
    };

    this.api.post<AvailabilityOverride>('/mentor/availability/overrides', payload).subscribe({
      next: (created) => {
        this.overrideSubmitting.set(false);
        this.overrides.update(list => [...list, created]);
        this.closeAddOverrideModal();
        this.showToastNotification(`Blackout date added for ${date}`);
      },
      error: (err) => {
        this.overrideSubmitting.set(false);
        this.errorMessage.set(err?.error?.message || 'Failed to add date override.');
      }
    });
  }

  deleteOverride(override: AvailabilityOverride): void {
    if (!override.id) return;
    this.api.delete(`/mentor/availability/overrides/${override.id}`).subscribe({
      next: () => {
        this.overrides.update(list => list.filter(o => o.id !== override.id));
        this.showToastNotification(`Removed override for ${override.date}`);
      },
      error: (err) => {
        this.errorMessage.set(err?.error?.message || 'Failed to remove date override.');
      }
    });
  }

  // --- Save All Availability ---
  saveAvailability(): void {
    this.saving.set(true);
    this.savedNotice.set(false);
    this.errorMessage.set('');

    const schedule = this.weekDays().map(d => {
      const slots = d.active ? d.times.map(t => {
        const parts = t.split('-').map(s => s.trim());
        return {
          start_time: parts[0] || '09:00',
          end_time: parts[1] || '17:00'
        };
      }).filter(s => s.start_time < s.end_time) : [];

      return {
        day_of_week: d.dayIndex,
        active: d.active && slots.length > 0,
        slots: slots
      };
    });

    const payload = {
      schedule,
      timezone: this.timezone(),
      buffer_minutes: this.bufferMinutes(),
      min_notice_hours: this.minNoticeHours(),
      booking_window_weeks: this.bookingWindowWeeks(),
      max_per_day: this.maxPerDay(),
      is_accepting_mentees: this.openToRequests()
    };

    this.api.post('/mentor/availability/weekly', payload).subscribe({
      next: (res: any) => {
        this.saving.set(false);
        this.showToastNotification('Availability schedule & calendar governance successfully saved!');
      },
      error: (err) => {
        this.saving.set(false);
        this.errorMessage.set(err?.error?.error || err?.error?.message || 'Failed to save availability settings.');
      }
    });
  }

  // --- Formatting Helpers ---
  formatSlotDisplay(timeStr: string): string {
    if (!timeStr) return '';
    const parts = timeStr.split('-').map(s => s.trim());
    if (parts.length === 2 && parts[0] && parts[1]) {
      return `${this.to12h(parts[0])} – ${this.to12h(parts[1])}`;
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

  private parseMinutes(timeStr: string): number {
    const [hStr, mStr] = timeStr.split(':');
    const h = parseInt(hStr, 10) || 0;
    const m = parseInt(mStr, 10) || 0;
    return h * 60 + m;
  }

  private showToastNotification(msg: string): void {
    this.savedNotice.set(true);
    setTimeout(() => this.savedNotice.set(false), 3800);
  }
}

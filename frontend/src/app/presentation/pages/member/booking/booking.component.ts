import { Component, inject, OnInit, signal, computed } from '@angular/core';
import { Router } from '@angular/router';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';
import { Mentor } from '@core/domain/models/mentor.model';
import { AppStore } from '@presentation/state/app.store';

@Component({
  selector: 'app-booking',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './booking.component.html',
  styleUrl: './booking.component.scss'
})
export class BookingComponent implements OnInit {
  private readonly router = inject(Router);
  private readonly store = inject(AppStore);
  private readonly mentorRepo = inject(MentorRepository);

  readonly mentor = signal<Mentor>({
    id: '',
    name: 'Executive Mentor',
    title: 'Staff Architect & Director',
    company: 'Enterprise Engineering',
    avatarUrl: '/images/avatars/default.svg',
    bio: 'Experienced mentor specializing in engineering leadership, promotions, and distributed systems architecture.',
    ratePerHour: 120,
    rating: 5.0,
    reviewsCount: 1,
    badge: 'Verified Mentor',
    verified: true,
    industry: 'Engineering Leadership',
    experienceYears: 10,
    topics: ['System design', 'Promotion cases', 'Leadership']
  });

  readonly topic = signal<string>('Career Growth & System Strategy');
  readonly outcome = signal<string>('Clear architecture roadmap and next promotion action items');
  readonly notes = signal<string>('');
  readonly shareGoals = signal<boolean>(true);
  readonly durationMinutes = signal<number>(45);
  readonly bookingDate = signal<string>('');
  readonly bookingTime = signal<string>('2:00 PM');

  readonly availableTimes = ['10:00 AM', '1:00 PM', '2:00 PM', '4:30 PM', '6:00 PM'];

  readonly calculatedPrice = computed(() => {
    const rate = this.mentor().ratePerHour;
    return rate ? Math.round((rate / 60) * this.durationMinutes()) : 95;
  });

  ngOnInit(): void {
    // Default to tomorrow's date formatted nicely
    const tomorrow = new Date();
    tomorrow.setDate(tomorrow.getDate() + 1);
    this.bookingDate.set(tomorrow.toISOString().split('T')[0]);

    const sel = this.store.selectedMentor();
    if (sel) {
      this.mentor.set(sel);
    } else {
      this.mentorRepo.getFeaturedMentors().subscribe(list => {
        if (list && list.length > 0) this.mentor.set(list[0]);
      });
    }
  }

  onBack(): void {
    this.router.navigate(['/member/mentor', this.mentor().id]);
  }

  onContinue(): void {
    const m = this.mentor();
    this.store.bookingIntent.set({
      mentorId: m.id,
      mentorName: m.name,
      topic: this.topic() || 'Mentorship Strategy Session',
      outcome: this.outcome(),
      durationMinutes: this.durationMinutes(),
      date: this.bookingDate(),
      time: this.bookingTime(),
      price: this.calculatedPrice()
    });
    this.router.navigate(['/member/payment']);
  }
}

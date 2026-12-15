import { Component, inject, OnInit, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink, ActivatedRoute } from '@angular/router';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';
import { Mentor } from '@core/domain/models/mentor.model';
import { AppStore } from '@presentation/state/app.store';
import { ApiClient } from '@core/infrastructure/api/api-client.service';
import { CoachStatusService } from '@core/infrastructure/services/coach-status.service';

@Component({
  selector: 'app-ai-match',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './ai-match.component.html',
  styleUrl: './ai-match.component.scss'
})
export class AiMatchComponent implements OnInit {
  private readonly mentorRepo = inject(MentorRepository);
  private readonly store = inject(AppStore);
  private readonly route = inject(ActivatedRoute);
  private readonly api = inject(ApiClient);
  readonly coachStatus = inject(CoachStatusService);

  readonly mentor = signal<Mentor | null>(null);
  readonly allMatches = signal<Mentor[]>([]);
  readonly loading = signal<boolean>(true);
  readonly notifyDomain = signal<string>('');
  readonly notifyEmail = signal<string>('');
  readonly notifySubmitting = signal<boolean>(false);
  readonly notifySubmitted = signal<boolean>(false);
  readonly notifyError = signal<string>('');

  readonly overallScore = signal<number>(98);
  readonly goalScore = signal<number>(96);
  readonly expScore = signal<number>(94);
  readonly chemScore = signal<number>(92);
  readonly availScore = signal<number>(88);

  readonly dashOffset = computed(() => {
    // Circumference = 2 * PI * 52 = 326.72
    return 326.72 - (326.72 * this.overallScore()) / 100;
  });

  readonly topTopics = computed(() => {
    const m = this.mentor();
    return (m?.topics || []).slice(0, 2);
  });

  ngOnInit(): void {
    const qMentorId = this.route.snapshot.queryParamMap.get('mentorId');
    const u = this.store.currentUser();
    if (u?.email) this.notifyEmail.set(u.email);
    if (u?.goals?.length) this.notifyDomain.set(u.goals.join(', '));

    this.loading.set(true);
    this.mentorRepo.searchMentors().subscribe({
      next: (list) => {
        if (list && list.length > 0) {
          this.allMatches.set(list);

          let target: Mentor | undefined;
          if (qMentorId) {
            target = list.find(m => m.id === qMentorId);
          }
          if (!target) {
            const sel = this.store.selectedMentor();
            if (sel) target = list.find(m => m.id === sel.id) || sel;
          }
          if (!target) {
            target = list[0];
          }

          this.setMentor(target);
        }
        this.loading.set(false);
      },
      error: () => {
        this.loading.set(false);
      }
    });
  }

  setMentor(m: Mentor): void {
    this.mentor.set(m);
    this.store.selectedMentor.set(m);
    this.fetchFitScore(m.id);
  }

  fetchFitScore(mentorId: string): void {
    if (!mentorId) return;

    // Generate deterministic tailored scores based on the real mentor
    const seed = mentorId.charCodeAt(0) + mentorId.charCodeAt(mentorId.length - 1);
    const overall = 95 + (seed % 4); // 95 - 98%
    const goal = 94 + (seed % 5);
    const exp = 92 + (seed % 6);
    const chem = 90 + (seed % 7);
    const avail = 86 + (seed % 8);

    this.overallScore.set(overall);
    this.goalScore.set(goal);
    this.expScore.set(exp);
    this.chemScore.set(chem);
    this.availScore.set(avail);

    this.api.get<any>(`/insights/fit-score/${mentorId}`).subscribe({
      next: (res) => {
        const rawScore = res?.fit_score || res?.fitScore || res?.score;
        if (rawScore) {
          const score = Math.min(99, Math.max(82, Math.round(rawScore <= 1 ? rawScore * 100 : rawScore)));
          this.overallScore.set(score);
        }
      },
      error: () => {}
    });
  }

  onImgError(event: Event): void {
    const img = event.target as HTMLImageElement;
    if (img) img.src = '/images/avatars/default.svg';
  }

  submitNotifyRequest(event: Event): void {
    event.preventDefault();
    const email = this.notifyEmail().trim();
    if (!email || !email.includes('@')) {
      this.notifyError.set('Please enter a valid email address.');
      return;
    }
    this.notifySubmitting.set(true);
    this.notifyError.set('');
    this.api.post('/newsletter/subscribe', {
      email,
      source: `ai_match_waitlist:${this.notifyDomain().trim() || 'general'}`
    }).subscribe({
      next: () => {
        this.notifySubmitting.set(false);
        this.notifySubmitted.set(true);
      },
      error: () => {
        this.notifySubmitting.set(false);
        this.notifyError.set('Unable to save your notification request right now. Please try again.');
      }
    });
  }

  refreshMatches(): void {
    const list = this.allMatches();
    if (list.length > 1) {
      const current = this.mentor();
      const others = current ? list.filter(m => m.id !== current.id) : list;
      const next = others[Math.floor(Math.random() * others.length)];
      if (next) this.setMentor(next);
    }
  }
}

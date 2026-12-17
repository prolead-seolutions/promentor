import { Component, inject } from '@angular/core';
import { Router } from '@angular/router';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ReviewRepository } from '@core/domain/repositories/review.repository';
import { SubmitReviewRequest } from '@core/domain/models/review.model';
import { AppStore } from '@presentation/state/app.store';

@Component({
  selector: 'app-review',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './review.component.html',
  styleUrl: './review.component.scss'
})
export class ReviewComponent {
  private readonly router = inject(Router);
  private readonly store = inject(AppStore);
  private readonly reviewRepo = inject(ReviewRepository);

  readonly mentor = this.store.selectedMentor() || { name: 'Executive Mentor' };

  rating = 5;
  shiftText = '';
  commit1 = true;
  commit2 = true;
  commit3 = false;
  sharePublicly = true;
  submitting = false;

  setRating(r: number): void {
    this.rating = r;
  }

  onSubmitReview(): void {
    if (this.rating < 1) return;
    this.submitting = true;

    const currentSession = this.store.activeSession() || this.store.confirmedSession();
    const sessionId = currentSession?.id;
    if (!sessionId) {
      this.submitting = false;
      return;
    }

    const req: SubmitReviewRequest = {
      sessionId,
      revieweeId: (currentSession as any)?.mentorId || (this.mentor as any)?.id || '',
      rating: this.rating,
      feedback: this.shiftText || 'Transformational mentorship session.',
      publicReview: this.sharePublicly
    } as any;

    this.reviewRepo.submitReview(req).subscribe({
      next: () => {
        this.submitting = false;
        this.router.navigate(['/mentee/progress']);
      },
      error: () => {
        this.submitting = false;
      }
    });
  }
}

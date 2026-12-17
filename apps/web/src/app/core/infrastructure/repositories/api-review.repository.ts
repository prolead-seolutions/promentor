import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { ReviewRepository } from '../../domain/repositories/review.repository';
import { SessionReview, SubmitReviewRequest, ReviewReplyRequest } from '../../domain/models/review.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiReviewRepository extends ReviewRepository {
  private readonly api = inject(ApiClient);

  submitReview(request: SubmitReviewRequest): Observable<SessionReview> {
    const reqAny = request as any;
    return this.api.post<SessionReview>('/reviews', {
      session_id: reqAny.session_id ?? reqAny.sessionId ?? '',
      reviewee_id: reqAny.reviewee_id ?? reqAny.revieweeId ?? reqAny.mentorId ?? '',
      rating: reqAny.rating ?? 5,
      comment: reqAny.comment ?? reqAny.publicReview ?? reqAny.feedback ?? ''
    });
  }

  getUserReviews(userId: string): Observable<SessionReview[]> {
    return this.api.get<SessionReview[]>(`/reviews/user/${userId}`);
  }

  getSessionReview(sessionId: string): Observable<SessionReview | null> {
    return this.api.get<SessionReview | null>(`/reviews/session/${sessionId}`);
  }

  replyToReview(reviewId: string, reply: ReviewReplyRequest): Observable<SessionReview> {
    return this.api.post<SessionReview>(`/reviews/${reviewId}/reply`, reply);
  }

  suggestReplyTemplates(reviewId: string): Observable<{ templates: string[] }> {
    return this.api.get<{ templates: string[] }>(`/reviews/${reviewId}/suggest-templates`);
  }

  flagReview(reviewId: string, reason: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/reviews/${reviewId}/flag`, { reason });
  }
}

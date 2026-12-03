import { Observable } from 'rxjs';
import { SessionReview, SubmitReviewRequest, ReviewReplyRequest } from '../models/review.model';

export abstract class ReviewRepository {
  abstract submitReview(request: SubmitReviewRequest): Observable<SessionReview>;
  abstract getUserReviews(userId: string): Observable<SessionReview[]>;
  abstract getSessionReview(sessionId: string): Observable<SessionReview | null>;
  abstract replyToReview(reviewId: string, reply: ReviewReplyRequest): Observable<SessionReview>;
  abstract suggestReplyTemplates(reviewId: string): Observable<{ templates: string[] }>;
  abstract flagReview(reviewId: string, reason: string): Observable<{ success: boolean }>;
}

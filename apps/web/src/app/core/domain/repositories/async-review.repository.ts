import { Observable } from 'rxjs';
import { AsyncReview, AsyncReviewRequest } from '../models/async-review.model';

export abstract class AsyncReviewRepository {
  abstract listTeardowns(): Observable<AsyncReview[]>;
  abstract requestTeardown(request: AsyncReviewRequest): Observable<AsyncReview>;
  abstract getTeardown(id: string): Observable<AsyncReview>;
  abstract deliverTeardown(id: string, videoUrl: string, feedback: string): Observable<AsyncReview>;
  abstract rateTeardown(id: string, rating: number): Observable<AsyncReview>;
}

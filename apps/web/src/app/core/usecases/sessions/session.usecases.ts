import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { SessionRepository } from '../../domain/repositories/session.repository';
import { MentorshipSession, BookingRequest, PaymentIntent } from '../../domain/models/session.model';

@Injectable({ providedIn: 'root' })
export class GetUserSessionsUseCase {
  private readonly sessionRepo = inject(SessionRepository);

  execute(userId?: string, role?: string): Observable<MentorshipSession[]> {
    return this.sessionRepo.getSessions(userId, role);
  }
}

@Injectable({ providedIn: 'root' })
export class BookSessionUseCase {
  private readonly sessionRepo = inject(SessionRepository);

  execute(request: BookingRequest): Observable<MentorshipSession> {
    return this.sessionRepo.bookSession(request);
  }
}

@Injectable({ providedIn: 'root' })
export class ProcessPaymentUseCase {
  private readonly sessionRepo = inject(SessionRepository);

  execute(sessionId: string, paymentMethodId: string): Observable<PaymentIntent> {
    return this.sessionRepo.processPayment(sessionId, paymentMethodId);
  }
}

@Injectable({ providedIn: 'root' })
export class CompleteSessionUseCase {
  private readonly sessionRepo = inject(SessionRepository);

  execute(sessionId: string, rating?: number, reviewText?: string): Observable<MentorshipSession> {
    return this.sessionRepo.completeSession(sessionId, rating, reviewText);
  }
}

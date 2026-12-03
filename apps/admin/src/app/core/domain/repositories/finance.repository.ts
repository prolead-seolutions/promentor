import { Observable } from 'rxjs';
import { PlatformFinancialOverview, EscrowHold } from '../models';

export abstract class FinanceRepository {
  abstract getFinancialOverview(): Observable<PlatformFinancialOverview>;
  abstract releaseEscrow(sessionId: string): Observable<{ success: boolean }>;
  abstract refundEscrow(sessionId: string): Observable<{ success: boolean }>;
  abstract batchProcessPayouts(): Observable<{ processedCount: number; totalCents: number }>;
}

import { Observable } from 'rxjs';
import { LiveSessionRoom, SupplyDemandImbalance, CallQualityPlatformMetrics } from '../models';

export abstract class SessionsOpsRepository {
  abstract getLiveRooms(): Observable<LiveSessionRoom[]>;
  abstract getLiquidityMetrics(): Observable<SupplyDemandImbalance[]>;
  abstract rescueSession(roomId: string, targetMentorId?: string): Observable<{ success: boolean; message: string }>;
  abstract getCallQualityMetrics(): Observable<CallQualityPlatformMetrics>;
}

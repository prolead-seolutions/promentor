import { Observable } from 'rxjs';
import { LiveSessionRoom, SupplyDemandImbalance } from '../models';

export abstract class SessionsOpsRepository {
  abstract getLiveRooms(): Observable<LiveSessionRoom[]>;
  abstract getLiquidityMetrics(): Observable<SupplyDemandImbalance[]>;
  abstract rescueSession(roomId: string): Observable<{ success: boolean; message: string }>;
}

import { Observable } from 'rxjs';
import {
  FunnelEventPayload,
  FunnelMetrics,
  ContentAnalytics,
  UserGrowthMetrics
} from '../models/analytics.model';

export abstract class AnalyticsRepository {
  abstract recordFunnelEvent(event: FunnelEventPayload): Observable<{ success: boolean }>;
  abstract getFunnelMetrics(): Observable<FunnelMetrics>;
  abstract getContentAnalytics(contentId: string): Observable<ContentAnalytics>;
  abstract recordContentView(contentId: string): Observable<{ success: boolean }>;
  abstract getUserGrowth(): Observable<UserGrowthMetrics>;
  abstract getPlatformHealth(): Observable<any>;
}

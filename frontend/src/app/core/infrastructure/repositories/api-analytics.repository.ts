import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { AnalyticsRepository } from '../../domain/repositories/analytics.repository';
import {
  FunnelEventPayload,
  FunnelMetrics,
  ContentAnalytics,
  UserGrowthMetrics
} from '../../domain/models/analytics.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiAnalyticsRepository extends AnalyticsRepository {
  private readonly api = inject(ApiClient);

  recordFunnelEvent(event: FunnelEventPayload): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>('/analytics/funnel/event', event);
  }

  getFunnelMetrics(): Observable<FunnelMetrics> {
    return this.api.get<FunnelMetrics>('/analytics/funnel');
  }

  getContentAnalytics(contentId: string): Observable<ContentAnalytics> {
    return this.api.get<ContentAnalytics>(`/analytics/content/${contentId}`);
  }

  recordContentView(contentId: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/analytics/content/${contentId}/view`, {});
  }

  getUserGrowth(): Observable<UserGrowthMetrics> {
    return this.api.get<UserGrowthMetrics>('/analytics/growth');
  }

  getPlatformHealth(): Observable<any> {
    return this.api.get<any>('/analytics/platform');
  }
}

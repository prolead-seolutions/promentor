import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { InsightsRepository } from '../../domain/repositories/insights.repository';
import {
  FitScoreResult,
  ProfileGapAnalysis,
  PersonalizedFeedItem,
  SentimentAnalysisResult
} from '../../domain/models/insights.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiInsightsRepository extends InsightsRepository {
  private readonly api = inject(ApiClient);

  getFitScore(mentorId: string): Observable<FitScoreResult> {
    return this.api.get<FitScoreResult>(`/insights/fit-score/${mentorId}`);
  }

  getProfileGaps(): Observable<ProfileGapAnalysis> {
    return this.api.get<ProfileGapAnalysis>('/insights/profile-gaps');
  }

  getPersonalizedFeed(): Observable<PersonalizedFeedItem[]> {
    return this.api.get<PersonalizedFeedItem[]>('/insights/feed');
  }

  getGoalEstimate(mentorId: string): Observable<{ estimatedWeeks: number; confidence: number; rationale: string }> {
    return this.api.get<{ estimatedWeeks: number; confidence: number; rationale: string }>(`/insights/goal-estimate/${mentorId}`);
  }

  getAutoTags(sessionId: string): Observable<string[]> {
    return this.api.get<string[]>(`/insights/session/${sessionId}/tags`);
  }

  getSentimentTimeline(sessionId: string): Observable<SentimentAnalysisResult> {
    return this.api.get<SentimentAnalysisResult>(`/insights/session/${sessionId}/sentiment`);
  }

  getSimilarSessions(sessionId: string): Observable<any[]> {
    return this.api.get<any[]>(`/insights/similar-sessions/${sessionId}`);
  }
}

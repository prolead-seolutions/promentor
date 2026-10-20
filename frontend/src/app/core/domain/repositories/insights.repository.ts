import { Observable } from 'rxjs';
import {
  FitScoreResult,
  ProfileGapAnalysis,
  PersonalizedFeedItem,
  SentimentAnalysisResult
} from '../models/insights.model';

export abstract class InsightsRepository {
  abstract getFitScore(mentorId: string): Observable<FitScoreResult>;
  abstract getProfileGaps(): Observable<ProfileGapAnalysis>;
  abstract getPersonalizedFeed(): Observable<PersonalizedFeedItem[]>;
  abstract getGoalEstimate(mentorId: string): Observable<{ estimatedWeeks: number; confidence: number; rationale: string }>;
  abstract getAutoTags(sessionId: string): Observable<string[]>;
  abstract getSentimentTimeline(sessionId: string): Observable<SentimentAnalysisResult>;
  abstract getSimilarSessions(sessionId: string): Observable<any[]>;
}

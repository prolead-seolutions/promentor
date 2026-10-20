export interface FitScoreResult {
  mentorId: string;
  menteeId: string;
  overallScore: number;
  factors: {
    skillOverlap: number;
    careerTrajectoryMatch: number;
    communicationStyleMatch: number;
    cadenceAlignment: number;
  };
  explanation: string;
}

export interface ProfileGapAnalysis {
  mentorId: string;
  missingHighDemandSkills: string[];
  suggestedAdditions: string[];
  competitiveRateRange: { min: number; max: number; recommended: number };
}

export interface PersonalizedFeedItem {
  id: string;
  type: 'mentor_recommendation' | 'content' | 'session_reminder' | 'milestone';
  title: string;
  subtitle: string;
  actionUrl: string;
  score: number;
}

export interface SentimentAnalysisResult {
  sessionId: string;
  overallSentiment: 'positive' | 'neutral' | 'challenging';
  sentimentScoresTimeline: { timestampSeconds: number; score: number }[];
  keyThemes: string[];
}

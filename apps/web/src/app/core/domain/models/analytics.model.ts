export interface FunnelEventPayload {
  eventName: string;
  stepNumber: number;
  funnelName: string;
  metadata?: Record<string, any>;
}

export interface FunnelMetrics {
  funnelName: string;
  steps: { stepName: string; visitors: number; dropoffPercent: number }[];
  overallConversionPercent: number;
}

export interface ContentAnalytics {
  contentId: string;
  views: number;
  uniqueReaders: number;
  averageReadTimeSeconds: number;
  bookmarksCount: number;
  likesCount: number;
}

export interface UserGrowthMetrics {
  newSignupsThisMonth: number;
  newMentorsThisMonth: number;
  activeUsersMonthly: number;
  retentionRatePercent: number;
}

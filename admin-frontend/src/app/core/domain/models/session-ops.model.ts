export interface LiveSessionRoom {
  id: string;
  mentorName: string;
  menteeName: string;
  topic: string;
  startedAt: string;
  durationMinutes?: number;
  packetLossPercent: number;
  latencyMs: number;
  quality?: 'excellent' | 'good' | 'poor';
  status: 'active' | 'reconnecting' | 'flagged' | 'ended';
  recordingUrl?: string;
}

export interface CallQualityPlatformMetrics {
  total_calls_tracked: number;
  avg_round_trip_time_ms: number;
  avg_packet_loss_pct: number;
  avg_jitter_ms?: number;
  mos_score?: number;
  quality_distribution: {
    excellent: number;
    good: number;
    poor: number;
  };
  reconnection_rate_pct: number;
  total_minutes_streamed: number;
  active_degraded_sessions?: number;
}

export interface SupplyDemandImbalance {
  category: string;
  weeklySearches: number;
  activeMentors: number;
  ratio: number;
  status: 'healthy' | 'underserved' | 'critical';
}

export interface LiveSessionRoom {
  id: string;
  mentorName: string;
  menteeName: string;
  topic: string;
  startedAt: string;
  durationMinutes?: number;
  packetLossPercent: number;
  latencyMs: number;
  status: 'active' | 'reconnecting' | 'flagged' | 'ended';
  recordingUrl?: string;
}

export interface SupplyDemandImbalance {
  category: string;
  weeklySearches: number;
  activeMentors: number;
  ratio: number;
  status: 'healthy' | 'underserved' | 'critical';
}

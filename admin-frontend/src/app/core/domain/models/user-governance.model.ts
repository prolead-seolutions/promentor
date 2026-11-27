export interface AdminStats {
  totalUsers: number;
  totalMentors: number;
  totalMentees: number;
  totalSessions: number;
  activeDisputes: number;
  totalEscrowHeldCents: number;
}

export interface AdminUserSummary {
  id: string;
  email: string;
  name: string;
  firstName?: string;
  lastName?: string;
  role: string;
  isActive: boolean;
  isMentorApproved: boolean;
  isShadowbanned?: boolean;
  commissionRateOverride?: number;
  createdAt: string;
  lastLoginAt?: string;
  hourlyRateCents?: number;
  industry?: string;
  sessionsCount?: number;
}

export interface UserStrike {
  id: string;
  userId: string;
  reason: string;
  severity: 'warning' | 'temporary_ban' | 'permanent_suspension';
  createdAt: string;
}

export interface MentorQualityMetrics {
  mentor_id: string;
  average_rating: number;
  total_reviews: number;
  completed_sessions: number;
  cancelled_sessions: number;
  cancellation_rate: number;
  response_time_mins: number;
  quality_score: number;
}

export interface AdminRole {
  id: string;
  name: string;
  description: string;
  permissions: string[];
}

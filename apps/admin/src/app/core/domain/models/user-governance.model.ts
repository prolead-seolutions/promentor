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
  emailVerifiedAt?: string | null;
}

/** Full admin view of a single user, returned by GET /admin/users/{id}. */
export interface AdminUserDetail {
  id: string;
  email: string;
  role: string;
  isActive: boolean;
  emailVerifiedAt: string | null;
  isMfaEnabled: boolean;
  oauthProvider?: string;
  termsVersion?: string;
  termsAcceptedAt?: string | null;
  createdAt: string;
  updatedAt: string;
  profile: Record<string, any>;
  application: Record<string, any> | null;
  stats: {
    sessionsAsMentee: number;
    sessionsAsMentor: number;
    completedSessions: number;
    activeLoginSessions: number;
  };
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

export interface MentorReliabilityScorecard {
  mentor_id: string;
  mentor_name: string;
  mentor_email: string;
  industry: string;
  punctuality_percent: number;
  avg_delay_minutes: number;
  completion_rate: number;
  no_show_count: number;
  reliability_grade: string;
  total_sessions_hosted: number;
  standby_rescue_optin: boolean;
}

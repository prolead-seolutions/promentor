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

export interface AdminRole {
  id: string;
  name: string;
  description: string;
  permissions: string[];
}

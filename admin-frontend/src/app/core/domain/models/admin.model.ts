export interface AdminStats {
  totalUsers: number;
  totalMentors: number;
  totalMentees: number;
  totalSessions: number;
  activeDisputes?: number;
  totalEscrowHeldCents?: number;
}

export interface AdminUserSummary {
  id: string;
  email: string;
  role: 'admin' | 'mentor' | 'mentee' | 'super_admin' | 'enterprise_admin';
  isActive: boolean;
  firstName?: string;
  lastName?: string;
  industry?: string;
  isMentorApproved?: boolean;
  isShadowbanned?: boolean;
  commissionRateOverride?: number;
  createdAt: string;
}

export interface AuditLogEntry {
  id: string;
  actorId: string;
  actorEmail: string;
  action: string;
  targetType: string;
  targetId: string;
  details?: string;
  ipAddress?: string;
  timestamp: string;
}

export interface PlatformFinancialOverview {
  totalEscrowCents: number;
  pendingPayoutsCents: number;
  monthlyVolumeCents: number;
  netRevenueCents: number;
  currency: string;
}

export interface SystemHealthReport {
  status: 'healthy' | 'degraded' | 'maintenance';
  dbLatencyMs: number;
  uptimeSeconds: number;
  activeWorkers: number;
  pendingOutboxCount: number;
  version: string;
}

export interface SecurityPolicy {
  mfaEnforcedForAdmins: boolean;
  sessionTimeoutMinutes: number;
  maxFailedLoginAttempts: number;
  passwordMinLength: number;
}

export interface FraudAlert {
  id: string;
  userId: string;
  userEmail: string;
  severity: 'low' | 'medium' | 'high' | 'critical';
  reason: string;
  triggeredAt: string;
  dismissed: boolean;
}

export interface FeatureFlag {
  key: string;
  description: string;
  enabled: boolean;
  rolloutPercentage: number;
}

export interface EscrowHold {
  sessionId: string;
  amountCents: number;
  currency: string;
  heldUntil: string;
  status: 'held' | 'released' | 'refunded' | 'disputed';
  mentorName: string;
  menteeName: string;
}

export interface ContentModerationItem {
  id: string;
  title: string;
  type: string;
  authorName: string;
  flagReason: string;
  reportedCount: number;
  status: 'pending' | 'approved' | 'removed';
}

export interface PricingRule {
  id: string;
  category: string;
  minHourlyRateCents: number;
  maxHourlyRateCents: number;
  surgeMultiplier: number;
}

export interface MarketingCampaign {
  id: string;
  name: string;
  discountCode: string;
  discountPercent: number;
  usageCount: number;
  maxUses: number;
  expiresAt: string;
  isActive: boolean;
}

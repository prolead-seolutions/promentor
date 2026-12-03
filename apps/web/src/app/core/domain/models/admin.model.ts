import { User } from './user.model';

export interface AdminStats {
  totalUsers: number;
  totalMentors: number;
  activeSessions: number;
  grossVolumeCents: number;
  escrowProtectedCents: number;
  monthlyGrowthPercent: number;
}

export interface AuditLogEntry {
  id: string;
  actorId: string;
  actorEmail: string;
  action: string;
  targetType: string;
  targetId: string;
  ipAddress: string;
  timestamp: string;
  details?: Record<string, any>;
}

export interface FlaggedItem {
  id: string;
  entityType: 'content' | 'review' | 'user';
  entityId: string;
  reason: string;
  flaggedBy: string;
  flaggedAt: string;
  status: 'pending' | 'resolved' | 'dismissed';
}

export interface PlatformFinancialOverview {
  totalVolumeCents: number;
  platformFeesCents: number;
  mentorPayoutsCents: number;
  escrowBalanceCents: number;
  pendingPayoutsCount: number;
}

export interface FeatureFlag {
  key: string;
  name: string;
  description: string;
  enabled: boolean;
  targetRole?: string;
}

export interface SecurityPolicy {
  requireMfaForMentors: boolean;
  sessionTimeoutMinutes: number;
  maxFailedLoginAttempts: number;
  ipWhitelistEnabled: boolean;
}

export interface SystemHealthDiagnostics {
  status: 'healthy' | 'degraded' | 'down';
  databaseConnected: boolean;
  redisConnected: boolean;
  workerActive: boolean;
  uptimeSeconds: number;
}

export interface OutboxEvent {
  id: string;
  eventType: string;
  payload: string;
  status: 'pending' | 'processed' | 'failed';
  retryCount: number;
  createdAt: string;
}

export interface RoleDefinition {
  id: string;
  name: string;
  description: string;
  permissions: string[];
}

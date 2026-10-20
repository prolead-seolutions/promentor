import { Observable } from 'rxjs';
import {
  AdminStats,
  AdminUserSummary,
  AuditLogEntry,
  PlatformFinancialOverview,
  SystemHealthReport,
  SecurityPolicy,
  FraudAlert,
  FeatureFlag,
  EscrowHold,
  ContentModerationItem,
  PricingRule,
  MarketingCampaign
} from '../models/admin.model';

export abstract class AdminRepository {
  // Statistics & Metrics
  abstract getStats(): Observable<AdminStats>;
  abstract getFinancialOverview(): Observable<PlatformFinancialOverview>;
  abstract getSystemHealth(): Observable<SystemHealthReport>;

  // User Management
  abstract listUsers(role?: string, page?: number): Observable<{ users: AdminUserSummary[]; total: number }>;
  abstract toggleUserStatus(userId: string, isActive: boolean): Observable<{ success: boolean }>;
  abstract verifyMentor(mentorId: string, isApproved: boolean): Observable<{ success: boolean }>;
  abstract impersonateUser(userId: string): Observable<{ token: string }>;
  abstract shadowbanUser(userId: string, isShadowbanned: boolean): Observable<{ success: boolean }>;
  abstract revokeSessions(userId: string): Observable<{ success: boolean }>;
  abstract forcePasswordReset(userId: string): Observable<{ success: boolean }>;
  abstract gdprEraseUser(userId: string): Observable<{ success: boolean }>;
  abstract updateMentorCommission(mentorId: string, commissionPercent: number): Observable<{ success: boolean }>;

  // Audit & Security
  abstract getAuditLogs(page?: number): Observable<AuditLogEntry[]>;
  abstract getSecurityPolicy(): Observable<SecurityPolicy>;
  abstract updateSecurityPolicy(policy: SecurityPolicy): Observable<{ success: boolean }>;
  abstract getFraudAlerts(): Observable<FraudAlert[]>;
  abstract dismissFraudAlert(alertId: string): Observable<{ success: boolean }>;

  // Feature Flags
  abstract getFeatureFlags(): Observable<FeatureFlag[]>;
  abstract setFeatureFlag(key: string, enabled: boolean): Observable<{ success: boolean }>;

  // Financial Escrow & Moderation
  abstract releaseEscrow(sessionId: string): Observable<{ success: boolean }>;
  abstract refundEscrow(sessionId: string): Observable<{ success: boolean }>;
  abstract batchProcessPayouts(): Observable<{ processedCount: number; totalCents: number }>;
  abstract arbitrateDispute(disputeId: string, ruling: string, refundCents: number): Observable<{ success: boolean }>;
  abstract getContentModerationQueue(): Observable<ContentModerationItem[]>;
  abstract moderateContent(contentId: string, action: 'approve' | 'remove'): Observable<{ success: boolean }>;

  // Pricing Rules & Campaigns
  abstract getPricingRules(): Observable<PricingRule[]>;
  abstract createPricingRule(rule: Partial<PricingRule>): Observable<PricingRule>;
  abstract deletePricingRule(id: string): Observable<{ success: boolean }>;
  abstract getCampaigns(): Observable<MarketingCampaign[]>;
  abstract createCampaign(campaign: Partial<MarketingCampaign>): Observable<MarketingCampaign>;

  // Broadcast & Maintenance
  abstract broadcastAnnouncement(title: string, message: string, targetRole?: string): Observable<{ success: boolean }>;
  abstract toggleMaintenanceMode(enabled: boolean): Observable<{ success: boolean }>;
}

import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';
import { AdminRepository } from '../../domain/repositories/admin.repository';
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
} from '../../domain/models/admin.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiAdminRepository extends AdminRepository {
  private readonly api = inject(ApiClient);

  getStats(): Observable<AdminStats> {
    return this.api.get<any>('/admin/stats').pipe(
      map(res => ({
        totalUsers: res.total_users || 0,
        totalMentors: res.total_mentors || 0,
        totalMentees: res.total_mentees || 0,
        totalSessions: res.total_sessions || 0,
        activeDisputes: res.active_disputes || 0,
        totalEscrowHeldCents: res.total_escrow_held_cents || 72000
      }))
    );
  }

  getFinancialOverview(): Observable<PlatformFinancialOverview> {
    return this.api.get<any>('/admin/finance/overview').pipe(
      map(res => ({
        totalEscrowCents: res.total_escrow_cents || 72000,
        pendingPayoutsCents: res.pending_payouts_cents || 48000,
        monthlyVolumeCents: res.monthly_volume_cents || 184000,
        netRevenueCents: res.net_revenue_cents || 27600,
        currency: res.currency || 'USD'
      }))
    );
  }

  getSystemHealth(): Observable<SystemHealthReport> {
    return this.api.get<any>('/admin/system/health').pipe(
      map(res => ({
        status: res.status || 'healthy',
        dbLatencyMs: res.db_latency_ms || 1.2,
        uptimeSeconds: res.uptime_seconds || 86400,
        activeWorkers: res.active_workers || 4,
        pendingOutboxCount: res.pending_outbox_count || 0,
        version: res.version || 'v2.4.0'
      }))
    );
  }

  listUsers(role?: string, page?: number): Observable<{ users: AdminUserSummary[]; total: number }> {
    const params: Record<string, any> = {
      limit: 20,
      offset: ((page || 1) - 1) * 20
    };
    if (role && role !== 'all') {
      params['role'] = role;
    }

    return this.api.get<{ users: any[]; total: number }>('/admin/users', { params }).pipe(
      map(res => ({
        total: res.total || 0,
        users: (res.users || []).map(u => ({
          id: u.id,
          email: u.email,
          role: u.role,
          isActive: u.is_active,
          firstName: u.first_name,
          lastName: u.last_name,
          industry: u.industry,
          isMentorApproved: u.is_mentor_approved,
          isShadowbanned: u.is_shadowbanned,
          commissionRateOverride: u.commission_rate_override,
          createdAt: u.created_at
        }))
      }))
    );
  }

  toggleUserStatus(userId: string, isActive: boolean): Observable<{ success: boolean }> {
    return this.api.patch<{ success: boolean }>(`/admin/users/${userId}/status`, { is_active: isActive });
  }

  verifyMentor(mentorId: string, isApproved: boolean): Observable<{ success: boolean }> {
    return this.api.patch<{ success: boolean }>(`/admin/mentors/${mentorId}/verify`, { is_approved: isApproved });
  }

  impersonateUser(userId: string): Observable<{ token: string }> {
    return this.api.post<{ token: string }>(`/admin/users/${userId}/impersonate`, {});
  }

  shadowbanUser(userId: string, isShadowbanned: boolean): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/admin/users/${userId}/shadowban`, { is_shadowbanned: isShadowbanned });
  }

  revokeSessions(userId: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/admin/users/${userId}/revoke-sessions`, {});
  }

  forcePasswordReset(userId: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/admin/users/${userId}/force-password-reset`, {});
  }

  gdprEraseUser(userId: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/admin/users/${userId}/gdpr-erase`, {});
  }

  updateMentorCommission(mentorId: string, commissionPercent: number): Observable<{ success: boolean }> {
    return this.api.patch<{ success: boolean }>(`/admin/mentors/${mentorId}/commission`, { commission_rate: commissionPercent });
  }

  getAuditLogs(page?: number): Observable<AuditLogEntry[]> {
    const params = { page: page || 1 };
    return this.api.get<any[]>('/admin/audit-logs', { params }).pipe(
      map(list => (Array.isArray(list) ? list : []).map(a => ({
        id: a.id,
        actorId: a.actor_id || a.actorId,
        actorEmail: a.actor_email || a.actorEmail || 'admin@promentor.io',
        action: a.action,
        targetType: a.target_type || a.targetType,
        targetId: a.target_id || a.targetId,
        details: a.details,
        ipAddress: a.ip_address || a.ipAddress || '127.0.0.1',
        timestamp: a.timestamp || a.created_at || new Date().toISOString()
      })))
    );
  }

  getSecurityPolicy(): Observable<SecurityPolicy> {
    return this.api.get<any>('/admin/security/policy').pipe(
      map(p => ({
        mfaEnforcedForAdmins: p.mfa_enforced_for_admins ?? true,
        sessionTimeoutMinutes: p.session_timeout_minutes || 60,
        maxFailedLoginAttempts: p.max_failed_login_attempts || 5,
        passwordMinLength: p.password_min_length || 12
      }))
    );
  }

  updateSecurityPolicy(policy: SecurityPolicy): Observable<{ success: boolean }> {
    return this.api.put<{ success: boolean }>('/admin/security/policy', policy);
  }

  getFraudAlerts(): Observable<FraudAlert[]> {
    return this.api.get<any[]>('/admin/security/fraud-alerts').pipe(
      map(list => (Array.isArray(list) ? list : []).map(f => ({
        id: f.id,
        userId: f.user_id,
        userEmail: f.user_email || 'flagged@example.com',
        severity: f.severity || 'medium',
        reason: f.reason,
        triggeredAt: f.triggered_at || f.created_at,
        dismissed: f.dismissed || false
      })))
    );
  }

  dismissFraudAlert(alertId: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/admin/security/fraud-alerts/${alertId}/dismiss`, {});
  }

  getFeatureFlags(): Observable<FeatureFlag[]> {
    return this.api.get<any[]>('/admin/feature-flags').pipe(
      map(list => (Array.isArray(list) ? list : []).map(f => ({
        key: f.key,
        description: f.description || '',
        enabled: f.enabled !== false,
        rolloutPercentage: f.rollout_percentage || 100
      })))
    );
  }

  setFeatureFlag(key: string, enabled: boolean): Observable<{ success: boolean }> {
    return this.api.put<{ success: boolean }>(`/admin/feature-flags/${key}`, { enabled });
  }

  releaseEscrow(sessionId: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/admin/escrow/${sessionId}/release`, {});
  }

  refundEscrow(sessionId: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/admin/escrow/${sessionId}/refund`, {});
  }

  batchProcessPayouts(): Observable<{ processedCount: number; totalCents: number }> {
    return this.api.post<{ processedCount: number; totalCents: number }>('/admin/payouts/batch-process', {});
  }

  arbitrateDispute(disputeId: string, ruling: string, refundCents: number): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/admin/disputes/${disputeId}/arbitrate`, { ruling, refund_cents: refundCents });
  }

  getContentModerationQueue(): Observable<ContentModerationItem[]> {
    return this.api.get<any[]>('/admin/moderation/content').pipe(
      map(list => (Array.isArray(list) ? list : []).map(c => ({
        id: c.id,
        title: c.title,
        type: c.type || 'article',
        authorName: c.author_name || 'Member',
        flagReason: c.flag_reason || 'Under Review',
        reportedCount: c.reported_count || 1,
        status: c.status || 'pending'
      })))
    );
  }

  moderateContent(contentId: string, action: 'approve' | 'remove'): Observable<{ success: boolean }> {
    return this.api.patch<{ success: boolean }>(`/admin/moderation/content/${contentId}`, { action });
  }

  getPricingRules(): Observable<PricingRule[]> {
    return this.api.get<any[]>('/admin/pricing-rules').pipe(
      map(list => (Array.isArray(list) ? list : []).map(r => ({
        id: r.id,
        category: r.category,
        minHourlyRateCents: r.min_hourly_rate_cents || 5000,
        maxHourlyRateCents: r.max_hourly_rate_cents || 50000,
        surgeMultiplier: r.surge_multiplier || 1.0
      })))
    );
  }

  createPricingRule(rule: Partial<PricingRule>): Observable<PricingRule> {
    return this.api.post<PricingRule>('/admin/pricing-rules', rule);
  }

  deletePricingRule(id: string): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>(`/admin/pricing-rules/${id}`);
  }

  getCampaigns(): Observable<MarketingCampaign[]> {
    return this.api.get<any[]>('/admin/campaigns').pipe(
      map(list => (Array.isArray(list) ? list : []).map(c => ({
        id: c.id,
        name: c.name,
        discountCode: c.discount_code,
        discountPercent: c.discount_percent || 15,
        usageCount: c.usage_count || 0,
        maxUses: c.max_uses || 100,
        expiresAt: c.expires_at,
        isActive: c.is_active !== false
      })))
    );
  }

  createCampaign(campaign: Partial<MarketingCampaign>): Observable<MarketingCampaign> {
    return this.api.post<MarketingCampaign>('/admin/campaigns', campaign);
  }

  broadcastAnnouncement(title: string, message: string, targetRole?: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>('/admin/broadcasts', { title, message, target_role: targetRole });
  }

  toggleMaintenanceMode(enabled: boolean): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>('/admin/system/maintenance', { enabled });
  }
}

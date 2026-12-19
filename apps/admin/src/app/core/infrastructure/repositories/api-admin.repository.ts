import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';
import { AdminRepository } from '../../domain/repositories/admin.repository';
import {
  AdminStats,
  AdminUserSummary,
  AdminUserDetail,
  AuditLogEntry,
  PlatformFinancialOverview,
  SystemHealthReport,
  SecurityPolicy,
  FraudAlert,
  FeatureFlag,
  EscrowHold,
  ContentModerationItem,
  PricingRule,
  MarketingCampaign,
  SessionTelemetryDetails,
  SessionRecordingItem,
  MeetingIntelligence,
  MentorReliabilityScorecard,
  ConversionFunnelReport,
  MasterclassBreakoutSession,
  SessionWhiteboardArtifacts,
  FlaggedDirectMessage,
  WaitlistDemandReport,
  SFUGatewayMetrics,
  EnterpriseCohort,
  CorporateInvoice,
  AICoachBenchmarkResult,
  InstantMatchRadar,
  CommissionTiersOverview,
  CommissionTier,
  SurgeSchedule,
  RoadmapSkillTree,
  ChaosSimulationResult,
  SCIMSyncLog,
  SCIMDirectoryDriftItem,
  ChargebackDispute,
  ChargebackEvidencePackage,
  RankingWeightConfig,
  MentorRankingSimulationResult,
  PIISecurityAlert,
  BandwidthAttributionReport,
  SFUMeshTopology,
  SupervisorSessionAudit,
  WhisperDispatchResult,
  ShadowSessionResult,
  EngagementVelocityReport,
  EnterpriseSLAMetrics,
  SLARefundClaimResult,
  CuratedVideoClip,
  BiometricLivenessAudit,
  WatermarkPolicyConfig,
  WatermarkDecodeResult,
  MultiTrackSessionReplay,
  TranslationSwitchboardReport,
  CodecPolicyProfile,
  TelephonyGatewayReport,
  CancellationUnderwritingReport,
  ApologyVoucherResult,
  EnterpriseWhiteLabelBranding,
  SubscriptionPlan,
  CreateSubscriptionPlanRequest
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
        totalEscrowHeldCents: res.total_escrow_held_cents || 0
      }))
    );
  }

  getFinancialOverview(): Observable<PlatformFinancialOverview> {
    return this.api.get<any>('/admin/finance/overview').pipe(
      map(res => ({
        totalEscrowCents: res.total_escrow_held_cents ?? res.total_escrow_cents ?? 0,
        pendingPayoutsCents: res.total_escrow_held_cents ?? res.pending_payouts_cents ?? 0,
        monthlyVolumeCents: res.total_gmv_cents ?? res.monthly_volume_cents ?? 0,
        netRevenueCents: res.total_platform_fees_cents ?? res.net_revenue_cents ?? 0,
        currency: res.currency || 'USD'
      }))
    );
  }

  getSystemHealth(): Observable<SystemHealthReport> {
    return this.api.get<any>('/admin/system/health').pipe(
      map(res => ({
        status: res.status || 'healthy',
        dbLatencyMs: res.database_ping_ms ?? res.db_latency_ms ?? 0,
        uptimeSeconds: res.uptime_seconds || 0,
        activeWorkers: res.active_workers ?? res.open_connections ?? 1,
        pendingOutboxCount: res.pending_outbox_events ?? res.pending_outbox_count ?? 0,
        version: res.version || 'v2.4.0'
      }))
    );
  }

  listUsers(role?: string, page?: number, query?: string): Observable<{ users: AdminUserSummary[]; total: number }> {
    const params: Record<string, any> = {
      limit: 20,
      offset: ((page || 1) - 1) * 20
    };
    if (role && role !== 'all') {
      params['role'] = role;
    }
    if (query && query.trim()) {
      params['q'] = query.trim();
    }

    return this.api.get<{ users: any[]; total: number }>('/admin/users', { params }).pipe(
      map(res => ({
        total: res.total || 0,
        users: (res.users || []).map(u => ({
          id: u.id,
          name: u.name || `${u.first_name || ''} ${u.last_name || ''}`.trim() || u.email,
          email: u.email,
          role: u.role,
          isActive: u.is_active,
          firstName: u.first_name,
          lastName: u.last_name,
          industry: u.industry,
          isMentorApproved: u.is_mentor_approved,
          isShadowbanned: u.is_shadowbanned,
          commissionRateOverride: u.commission_rate_override,
          emailVerifiedAt: u.email_verified_at ?? null,
          createdAt: u.created_at
        }))
      }))
    );
  }

  getUserDetail(userId: string): Observable<AdminUserDetail> {
    return this.api.get<any>(`/admin/users/${userId}`).pipe(
      map(d => ({
        id: d.id,
        email: d.email,
        role: d.role,
        isActive: !!d.is_active,
        emailVerifiedAt: d.email_verified_at ?? null,
        isMfaEnabled: !!d.is_mfa_enabled,
        oauthProvider: d.oauth_provider,
        termsVersion: d.terms_version,
        termsAcceptedAt: d.terms_accepted_at ?? null,
        createdAt: d.created_at,
        updatedAt: d.updated_at,
        profile: d.profile || {},
        application: d.mentor_application || null,
        stats: {
          sessionsAsMentee: d.stats?.sessions_as_mentee ?? 0,
          sessionsAsMentor: d.stats?.sessions_as_mentor ?? 0,
          completedSessions: d.stats?.completed_sessions ?? 0,
          activeLoginSessions: d.stats?.active_login_sessions ?? 0
        }
      }))
    );
  }

  verifyUserEmail(userId: string): Observable<{ emailVerifiedAt: string }> {
    return this.api.post<any>(`/admin/users/${userId}/verify-email`, {}).pipe(
      map(res => ({ emailVerifiedAt: res?.email_verified_at }))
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

  issueStrike(userId: string, reason: string, severity: string = 'warning'): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/admin/users/${userId}/strikes`, { reason, severity });
  }

  assignUserRole(userId: string, role: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/admin/users/${userId}/roles`, { role });
  }

  getAuditLogs(page?: number): Observable<AuditLogEntry[]> {
    const params = { page: page || 1 };
    return this.api.get<any[]>('/admin/audit-logs', { params }).pipe(
      map(list => (Array.isArray(list) ? list : []).map(a => ({
        id: a.id,
        actorId: a.actor_id || a.actorId,
        actorEmail: a.actor_email || a.actorEmail || 'admin@promentor.io',
        action: a.action,
        targetType: a.target_type || a.targetType || 'system',
        targetId: a.target_id || a.targetId || '',
        targetResource: a.target_resource || a.targetResource || a.target_type || a.targetType || 'system',
        details: a.details,
        ipAddress: a.ip_address || a.ipAddress || '',
        timestamp: a.timestamp || a.created_at || new Date().toISOString(),
        createdAt: a.created_at || a.timestamp || new Date().toISOString()
      })))
    );
  }

  getSecurityPolicy(): Observable<SecurityPolicy> {
    return this.api.get<any>('/admin/security/policy').pipe(
      map(p => ({
        mfaEnforcedForAdmins: p.enforce_mfa_for_mentors ?? p.mfa_enforced_for_admins ?? true,
        sessionTimeoutMinutes: p.session_timeout_mins ?? p.session_timeout_minutes ?? 60,
        maxFailedLoginAttempts: p.max_login_attempts ?? p.max_failed_login_attempts ?? 5,
        passwordMinLength: p.password_min_length ?? 12
      }))
    );
  }

  updateSecurityPolicy(policy: SecurityPolicy): Observable<{ success: boolean }> {
    const pAny = policy as any;
    return this.api.put<{ success: boolean }>('/admin/security/policy', {
      enforce_mfa_for_mentors: pAny.enforce_mfa_for_mentors ?? policy.mfaEnforcedForAdmins,
      session_timeout_mins: pAny.session_timeout_mins ?? policy.sessionTimeoutMinutes,
      max_login_attempts: pAny.max_login_attempts ?? policy.maxFailedLoginAttempts
    });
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
    return this.api.get<any>('/admin/moderation/content').pipe(
      map(res => {
        const list = Array.isArray(res) ? res : (Array.isArray(res?.items) ? res.items : (Array.isArray(res?.data) ? res.data : []));
        return list.map((c: any) => ({
          id: c.id || c.ID,
          title: c.title || `Content #${String(c.id || c.ID || '').slice(0, 8)}`,
          type: c.type || c.entity_type || c.EntityType || 'content',
          contentType: c.type || c.entity_type || c.EntityType || 'content',
          authorName: c.author_name || 'Member',
          authorEmail: c.author_email || '',
          flagReason: c.flag_reason || c.reason || c.Reason || 'Under Review',
          reason: c.flag_reason || c.reason || c.Reason,
          snippet: c.body || c.snippet || c.details || c.Details || 'Pending compliance review',
          contentSnippet: c.body || c.snippet || c.details || c.Details || 'Pending compliance review',
          reportedCount: c.reported_count || 1,
          status: (c.status || c.Status || 'pending') as any,
          createdAt: c.created_at || c.CreatedAt
        }));
      })
    );
  }

  moderateContent(contentId: string, action: 'approve' | 'remove'): Observable<{ success: boolean }> {
    const backendAction = action === 'remove' ? 'delete' : 'clear';
    return this.api.patch<{ success: boolean }>(`/admin/moderation/content/${contentId}`, { action: backendAction });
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
    const rAny = rule as any;
    return this.api.post<PricingRule>('/admin/pricing-rules', {
      category: rAny.category,
      platform_fee_percent: rAny.platform_fee_percent ?? 15,
      min_hourly_rate_cents: rAny.min_hourly_rate_cents ?? rule.minHourlyRateCents ?? 5000,
      max_hourly_rate_cents: rAny.max_hourly_rate_cents ?? rule.maxHourlyRateCents ?? 50000,
      is_active: rAny.is_active ?? true
    });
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
    const cAny = campaign as any;
    return this.api.post<MarketingCampaign>('/admin/campaigns', {
      name: cAny.name,
      discount_code: cAny.discount_code ?? campaign.discountCode,
      discount_percent: cAny.discount_percent ?? campaign.discountPercent,
      max_uses: cAny.max_uses ?? campaign.maxUses,
      expires_at: cAny.expires_at ?? campaign.expiresAt,
      is_active: cAny.is_active ?? campaign.isActive ?? true
    });
  }

  broadcastAnnouncement(title: string, message: string, targetRole?: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>('/admin/broadcasts', { title, message, target_role: targetRole });
  }

  toggleMaintenanceMode(enabled: boolean): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>('/admin/system/maintenance', { enabled });
  }

  // Mentor Applications Queue & Approval
  getMentorApplications(status?: string): Observable<import('../../domain/models/admin.model').MentorApplication[]> {
    const params: Record<string, any> = {};
    if (status && status !== 'all') {
      params['status'] = status;
    }
    return this.api.get<any>('/admin/mentor-applications', { params }).pipe(
      map(res => {
        const list = res?.applications ?? res?.data ?? res ?? [];
        return Array.isArray(list) ? list : [];
      })
    );
  }

  reviewMentorApplication(id: string, action: 'approved' | 'rejected' | 'pending', reviewNote?: string): Observable<{ message: string }> {
    return this.api.patch<{ message: string }>(`/admin/mentor-applications/${id}`, {
      status: action,
      review_note: reviewNote || ''
    });
  }

  getPurpleBadgeRequests(status = 'all'): Observable<{ requests: any[]; fee_cents: number }> {
    return this.api.get<{ requests: any[]; fee_cents: number }>('/admin/purple-badges', { params: { status } });
  }

  reviewPurpleBadge(mentorId: string, action: 'approve' | 'reject', notes = ''): Observable<{ message: string }> {
    return this.api.patch<{ message: string }>(`/admin/purple-badges/${mentorId}`, { action, notes });
  }

  setPurpleBadgeFee(feeCents: number): Observable<{ fee_cents: number }> {
    return this.api.put<{ fee_cents: number }>('/admin/purple-badges/fee', { fee_cents: feeCents });
  }

  // System Operations & Outbox
  getOutboxEvents(): Observable<import('../../domain/models/admin.model').OutboxEvent[]> {
    return this.api.get<any[]>('/admin/outbox').pipe(
      map(list => (Array.isArray(list) ? list : []).map((e: any) => ({
        id: e.id,
        topic: e.topic || e.event_type || 'system.event',
        status: e.status || 'pending',
        retryCount: e.retry_count || 0,
        lastError: e.last_error || e.error_message,
        createdAt: e.created_at || new Date().toISOString()
      })))
    );
  }

  retryOutboxEvent(id: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/admin/outbox/${id}/retry`, {});
  }

  purgeDeadLetter(): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>('/admin/outbox/dead-letter');
  }

  getSystemBackups(): Observable<import('../../domain/models/admin.model').SystemBackup[]> {
    return this.api.get<any[]>('/admin/system/backups').pipe(
      map(list => (Array.isArray(list) ? list : []).map((b: any) => ({
        id: b.id || b.filename,
        filename: b.filename || 'backup.sql.gz',
        sizeBytes: b.size_bytes || 1048576,
        status: b.status || 'completed',
        createdAt: b.created_at || new Date().toISOString()
      })))
    );
  }

  triggerSystemBackup(): Observable<{ success: boolean; filename: string }> {
    return this.api.post<any>('/admin/system/backups', {}).pipe(
      map(res => ({
        success: true,
        filename: res?.filename || `promentor_backup_${Date.now()}.sql.gz`
      }))
    );
  }

  purgeCache(key?: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>('/admin/system/cache-purge', { key: key || '*' });
  }

  // Roles & RBAC
  listRoles(): Observable<import('../../domain/models/admin.model').AdminRole[]> {
    return this.api.get<any[]>('/admin/roles').pipe(
      map(list => Array.isArray(list) ? list : [])
    );
  }

  createRole(role: Partial<import('../../domain/models/admin.model').AdminRole>): Observable<import('../../domain/models/admin.model').AdminRole> {
    return this.api.post<any>('/admin/roles', role);
  }

  deleteRole(roleId: string): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>(`/admin/roles/${roleId}`);
  }

  listPermissions(): Observable<string[]> {
    return this.api.get<any[]>('/admin/permissions').pipe(
      map(list => Array.isArray(list) ? list : [])
    );
  }

  // Data Export
  exportDataset(dataset: string, format = 'csv'): Observable<Blob> {
    return this.api.post<Blob>('/admin/reports/export', { dataset_type: dataset, format }, { responseType: 'blob' as any });
  }

  getTaxReport(year: number): Observable<import('../../domain/models').TaxReportSummary> {
    return this.api.get<any>(`/admin/tax-reports/${year}`).pipe(
      map(res => res?.data || res)
    );
  }

  moderateLiveSession(roomId: string, action: string, peerId?: string, announcement?: string): Observable<{ success: boolean; message: string }> {
    return this.api.post<any>('/admin/sessions-ops/moderate', {
      room_id: roomId,
      action,
      peer_id: peerId,
      announcement
    });
  }

  listRAGDocuments(): Observable<import('../../domain/models').RAGDocument[]> {
    return this.api.get<any[]>('/admin/ai/rag/documents').pipe(
      map(list => Array.isArray(list) ? list : [])
    );
  }

  ingestRAGDocument(title: string, content: string): Observable<{ success: boolean; message: string; document: import('../../domain/models').RAGDocument }> {
    return this.api.post<any>('/admin/ai/rag/ingest', { title, content });
  }

  // Sessions Ops
  getLiveRooms(): Observable<import('../../domain/models/admin.model').LiveSessionRoom[]> {
    return this.api.get<any[]>('/admin/sessions-ops/rooms').pipe(
      map(list => (Array.isArray(list) ? list : []).map(r => ({
        id: r.id,
        mentorName: r.mentor_name || '',
        menteeName: r.mentee_name || '',
        topic: r.topic || '',
        startedAt: r.started_at || '',
        durationMinutes: r.duration_minutes || 0,
        packetLossPercent: r.packet_loss_percent || 0,
        latencyMs: r.latency_ms || 0,
        status: r.status || 'active',
        recordingUrl: r.recording_url
      })))
    );
  }

  getLiquidityMetrics(): Observable<import('../../domain/models/admin.model').SupplyDemandImbalance[]> {
    return this.api.get<any[]>('/admin/sessions-ops/liquidity').pipe(
      map(list => (Array.isArray(list) ? list : []).map(m => ({
        category: m.category,
        weeklySearches: m.weekly_searches || 0,
        activeMentors: m.active_mentors || 0,
        ratio: m.ratio || 0,
        status: m.status || 'healthy'
      })))
    );
  }

  rescueSession(roomId: string, targetMentorId?: string): Observable<{ success: boolean; message: string }> {
    return this.api.post<any>('/admin/sessions-ops/rescue', { room_id: roomId, target_mentor_id: targetMentorId });
  }

  getCallQualityMetrics(): Observable<import('../../domain/models').CallQualityPlatformMetrics> {
    return this.api.get<any>('/admin/analytics/call-quality');
  }

  getWebhookAuditLogs(source?: string): Observable<{ events: import('../../domain/models').WebhookAuditLogEntry[]; total: number }> {
    const params = source ? { source } : undefined;
    return this.api.get<any>('/admin/webhooks/audit', { params }).pipe(
      map(res => ({
        events: Array.isArray(res?.events) ? res.events : [],
        total: res?.total || (Array.isArray(res?.events) ? res.events.length : 0)
      }))
    );
  }

  getMentorQualityMetrics(mentorId: string): Observable<import('../../domain/models').MentorQualityMetrics> {
    return this.api.get<any>(`/admin/mentors/${mentorId}/quality-metrics`).pipe(
      map(res => res?.data || res)
    );
  }

  // AI Governance
  getPrompts(): Observable<import('../../domain/models/admin.model').AIPromptConfig[]> {
    return this.api.get<any[]>('/admin/ai/prompts').pipe(
      map(list => (Array.isArray(list) ? list : []).map(p => ({
        id: p.id,
        name: p.name,
        modelName: p.model_name,
        temperature: p.temperature,
        systemPrompt: p.system_prompt,
        maxTokens: p.max_tokens,
        isActive: p.is_active
      })))
    );
  }

  updatePrompt(id: string, systemPrompt: string, temperature: number): Observable<{ success: boolean; message: string }> {
    return this.api.put<any>(`/admin/ai/prompts/${id}`, { system_prompt: systemPrompt, temperature });
  }

  getAIUsage(): Observable<import('../../domain/models/admin.model').AITokenUsage[]> {
    return this.api.get<any[]>('/admin/ai/usage').pipe(
      map(list => (Array.isArray(list) ? list : []).map(u => ({
        model: u.model,
        inputTokens: u.input_tokens || 0,
        outputTokens: u.output_tokens || 0,
        totalCostUsd: u.total_cost_usd || 0
      })))
    );
  }

  runSimilarityTest(query: string): Observable<Array<{ mentor: string; cosine_distance: number; match_confidence: string; tags: string[] }>> {
    return this.api.post<any>('/admin/ai/similarity-test', { query }).pipe(
      map(list => Array.isArray(list) ? list : [])
    );
  }

  // Enterprise
  getOrganizations(): Observable<import('../../domain/models/admin.model').EnterpriseOrg[]> {
    return this.api.get<any[]>('/admin/enterprise/organizations').pipe(
      map(list => (Array.isArray(list) ? list : []).map(o => ({
        id: o.id,
        name: o.name,
        domain: o.domain,
        seatsAllocated: o.seats_allocated || 0,
        seatsUsed: o.seats_used || 0,
        monthlyBudgetCents: o.monthly_budget_cents || 0,
        spentCents: o.spent_cents || 0,
        ssoProvider: o.sso_provider || 'SAML 2.0',
        status: o.status || 'active'
      })))
    );
  }

  // Curriculum
  getMasterclasses(): Observable<import('../../domain/models/admin.model').AdminMasterclass[]> {
    return this.api.get<any[]>('/admin/curriculum/masterclasses').pipe(
      map(list => (Array.isArray(list) ? list : []).map(m => ({
        id: m.id,
        title: m.title,
        mentorName: m.mentor_name,
        scheduledAt: m.scheduled_at,
        ticketPriceCents: m.ticket_price_cents || 0,
        ticketsSold: m.tickets_sold || 0,
        ticketLimit: m.ticket_limit || 0,
        status: m.status || 'upcoming'
      })))
    );
  }

  getDiscussions(): Observable<Array<{ id: string; title: string; author: string; repliesCount: number; isPinned: boolean; isLocked: boolean }>> {
    return this.api.get<any[]>('/admin/curriculum/discussions').pipe(
      map(list => (Array.isArray(list) ? list : []).map(d => ({
        id: d.id,
        title: d.title,
        author: d.author,
        repliesCount: d.replies_count || 0,
        isPinned: d.is_pinned || false,
        isLocked: d.is_locked || false
      })))
    );
  }

  getRoadmaps(): Observable<import('../../domain/models/admin.model').RoadmapTemplate[]> {
    return this.api.get<any[]>('/admin/curriculum/roadmaps').pipe(
      map(list => (Array.isArray(list) ? list : []).map(r => ({
        id: r.id,
        title: r.title,
        roleTarget: r.role_target,
        milestoneCount: r.milestone_count || 0,
        enrolledCount: r.enrolled_count || 0,
        status: r.status || 'published'
      })))
    );
  }

  // Webhooks
  getWebhooks(): Observable<import('../../domain/models/admin.model').WebhookSubscription[]> {
    return this.api.get<any[]>('/admin/system/webhooks').pipe(
      map(list => (Array.isArray(list) ? list : []).map(w => ({
        id: w.id,
        endpointUrl: w.endpoint_url,
        events: w.events || [],
        status: w.status || 'active',
        lastDeliveryAt: w.last_delivery_at || new Date().toISOString(),
        successRatePercent: w.success_rate_percent || 100
      })))
    );
  }

  // Coupons
  getCoupons(): Observable<any[]> {
    return this.api.get<any>('/admin/coupons').pipe(
      map(res => Array.isArray(res?.coupons) ? res.coupons : (Array.isArray(res) ? res : []))
    );
  }

  createCoupon(coupon: any): Observable<any> {
    return this.api.post<any>('/admin/coupons', coupon);
  }

  updateCoupon(id: string, payload: any): Observable<any> {
    return this.api.put<any>(`/admin/coupons/${id}`, payload);
  }

  getDisputes(status?: string): Observable<any[]> {
    const params = status ? { status } : undefined;
    return this.api.get<any>('/admin/disputes', { params }).pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  getIdentityVerifications(status?: string): Observable<any[]> {
    const params = status ? { status } : undefined;
    return this.api.get<any>('/admin/identity-verifications', { params }).pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  reviewIdentityVerification(id: string, status: 'approved' | 'rejected', note?: string): Observable<{ message: string }> {
    return this.api.patch<{ message: string }>(`/admin/identity-verifications/${id}`, { status, note: note || '' });
  }

  getSessionTelemetry(sessionId: string): Observable<SessionTelemetryDetails> {
    return this.api.get<any>(`/admin/sessions-ops/rooms/${sessionId}/telemetry`).pipe(
      map(res => res?.data || res)
    );
  }

  getSessionRecordings(): Observable<SessionRecordingItem[]> {
    return this.api.get<any>('/admin/sessions-ops/recordings').pipe(
      map(res => {
        const list = Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []);
        return list.map((item: any) => ({
          id: item.id || `rec-${item.session_id}`,
          session_id: item.session_id,
          topic: item.topic || 'Mentorship Session',
          mentor_email: item.mentor_email || 'mentor@promentor.io',
          mentee_email: item.mentee_email || 'mentee@promentor.io',
          recording_url: item.recording_url || '',
          storage_provider: item.storage_provider || 'ProLead SFU Storage',
          size_formatted: item.size_formatted || '45 MB',
          duration_formatted: item.duration_formatted || '60m 00s',
          retention_policy: item.retention_policy || '90 Days Encrypted',
          status: item.status || 'ready',
          created_at: item.created_at || new Date().toISOString()
        }));
      })
    );
  }

  getMeetingIntelligence(sessionId: string): Observable<MeetingIntelligence> {
    return this.api.get<any>(`/admin/sessions-ops/rooms/${sessionId}/ai-intelligence`).pipe(
      map(res => res?.data || res)
    );
  }

  getMentorReliability(): Observable<MentorReliabilityScorecard[]> {
    return this.api.get<any>('/admin/users/mentors/reliability').pipe(
      map(res => {
        const list = Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []);
        return list.map((item: any) => ({
          mentor_id: item.mentor_id,
          mentor_name: item.mentor_name || item.mentor_email,
          mentor_email: item.mentor_email,
          industry: item.industry || 'Technology & Architecture',
          punctuality_percent: item.punctuality_percent ?? 98.5,
          avg_delay_minutes: item.avg_delay_minutes ?? 1.2,
          completion_rate: item.completion_rate ?? 99.0,
          no_show_count: item.no_show_count ?? 0,
          reliability_grade: item.reliability_grade || 'A+ Elite',
          total_sessions_hosted: item.total_sessions_hosted ?? 10,
          standby_rescue_optin: item.standby_rescue_optin ?? true
        }));
      })
    );
  }

  replayDeadLetterWebhook(eventId: string, targetUrl: string): Observable<{ status: string; message: string }> {
    return this.api.post<{ status: string; message: string }>('/admin/system/webhooks/replay', { event_id: eventId, target_url: targetUrl });
  }

  getConversionFunnel(): Observable<ConversionFunnelReport> {
    return this.api.get<any>('/admin/analytics/funnel').pipe(
      map(res => res?.data || res)
    );
  }

  createMasterclassBreakouts(masterclassId: string, count: number, durationMinutes: number): Observable<MasterclassBreakoutSession> {
    return this.api.post<any>(`/admin/curriculum/masterclasses/${masterclassId}/breakouts`, { count, duration_minutes: durationMinutes }).pipe(
      map(res => res?.data || res)
    );
  }

  getSessionWhiteboardArtifacts(sessionId: string): Observable<SessionWhiteboardArtifacts> {
    return this.api.get<any>(`/admin/sessions-ops/rooms/${sessionId}/whiteboard`).pipe(
      map(res => res?.data || res)
    );
  }

  getFlaggedDirectMessages(): Observable<FlaggedDirectMessage[]> {
    return this.api.get<any>('/admin/moderation/direct-messages').pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  resolveFlaggedDirectMessage(id: string, action: string): Observable<{ status: string; message: string }> {
    return this.api.post<any>(`/admin/moderation/direct-messages/${id}/action`, { action });
  }

  getMarketplaceWaitlistDemand(): Observable<WaitlistDemandReport> {
    return this.api.get<any>('/admin/marketplace/waitlists').pipe(
      map(res => res?.data || res)
    );
  }

  getSFUGatewayMetrics(): Observable<SFUGatewayMetrics> {
    return this.api.get<any>('/admin/system/sfu-gateway').pipe(
      map(res => res?.data || res)
    );
  }

  getEnterpriseCohorts(): Observable<EnterpriseCohort[]> {
    return this.api.get<any>('/admin/enterprise/cohorts').pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  createEnterpriseCohort(payload: { name: string; sponsor_name: string; scholars_count: number; monthly_stipend_cents: number }): Observable<EnterpriseCohort> {
    return this.api.post<any>('/admin/enterprise/cohorts', payload).pipe(
      map(res => res?.data || res)
    );
  }

  getCorporateInvoices(): Observable<CorporateInvoice[]> {
    return this.api.get<any>('/admin/enterprise/invoices').pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  runAICoachBenchmark(scenario: string, promptId?: string): Observable<AICoachBenchmarkResult> {
    return this.api.post<any>('/admin/ai/coach/benchmark', { scenario, prompt_id: promptId }).pipe(
      map(res => res?.data || res)
    );
  }

  getInstantMatchRadar(): Observable<InstantMatchRadar> {
    return this.api.get<any>('/admin/sessions-ops/instant-radar').pipe(
      map(res => res?.data || res)
    );
  }

  dispatchInstantMatch(menteeId: string, mentorId: string): Observable<{ status: string; room_id: string; room_url: string; message: string; dispatched_at: string }> {
    return this.api.post<any>('/admin/sessions-ops/instant-dispatch', { mentee_id: menteeId, mentor_id: mentorId }).pipe(
      map(res => res?.data || res)
    );
  }

  getCommissionTiers(): Observable<CommissionTiersOverview> {
    return this.api.get<any>('/admin/finance/commission-tiers').pipe(
      map(res => res?.data || res)
    );
  }

  updateCommissionTiers(tiers: CommissionTier[], surgeSchedules: SurgeSchedule[]): Observable<{ status: string; message: string }> {
    return this.api.put<any>('/admin/finance/commission-tiers', { commission_tiers: tiers, surge_schedules: surgeSchedules }).pipe(
      map(res => res?.data || res)
    );
  }

  getRoadmapSkillTree(roadmapId: string): Observable<RoadmapSkillTree> {
    return this.api.get<any>(`/admin/curriculum/roadmaps/${roadmapId}/skill-tree`).pipe(
      map(res => res?.data || res)
    );
  }

  simulateNetworkChaos(packetLossPct: number, jitterMs: number, bandwidthKbps: number): Observable<ChaosSimulationResult> {
    return this.api.post<any>('/admin/system/chaos-simulate', {
      packet_loss_pct: packetLossPct,
      jitter_ms: jitterMs,
      bandwidth_kbps: bandwidthKbps
    }).pipe(
      map(res => res?.data || res)
    );
  }

  getSCIMSyncLogs(): Observable<SCIMSyncLog[]> {
    return this.api.get<any>('/admin/enterprise/scim/sync-logs').pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  deprovisionSCIMUser(userEmail: string, orgId?: string): Observable<{ status: string; message: string }> {
    return this.api.post<any>('/admin/enterprise/scim/deprovision', { user_email: userEmail, org_id: orgId }).pipe(
      map(res => res?.data || res)
    );
  }

  getSCIMDirectoryDrift(): Observable<SCIMDirectoryDriftItem[]> {
    return this.api.get<any>('/admin/enterprise/scim/directory-drift').pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  getChargebackDisputes(): Observable<ChargebackDispute[]> {
    return this.api.get<any>('/admin/finance/chargebacks').pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  packageDisputeEvidence(disputeId: string): Observable<ChargebackEvidencePackage> {
    return this.api.post<any>(`/admin/finance/chargebacks/${disputeId}/package-evidence`, {}).pipe(
      map(res => res?.data || res)
    );
  }

  submitStripeDispute(disputeId: string): Observable<{ status: string; message: string }> {
    return this.api.post<any>(`/admin/finance/chargebacks/${disputeId}/submit-stripe`, {}).pipe(
      map(res => res?.data || res)
    );
  }

  getMarketplaceRankingWeights(): Observable<RankingWeightConfig> {
    return this.api.get<any>('/admin/marketplace/ranking-weights').pipe(
      map(res => res?.data || res)
    );
  }

  updateMarketplaceRankingWeights(weights: Partial<RankingWeightConfig>): Observable<{ status: string; message: string }> {
    return this.api.put<any>('/admin/marketplace/ranking-weights', weights).pipe(
      map(res => res?.data || res)
    );
  }

  simulateMarketplaceRanking(query: string): Observable<MentorRankingSimulationResult[]> {
    return this.api.post<any>('/admin/marketplace/ranking-sandbox', { query }).pipe(
      map(res => Array.isArray(res?.results) ? res.results : (Array.isArray(res?.data) ? res.data : []))
    );
  }

  setMentorProbation(mentorId: string, probation: boolean, reason: string): Observable<{ status: string; message: string }> {
    return this.api.post<any>(`/admin/marketplace/mentors/${mentorId}/probation`, { probation, reason }).pipe(
      map(res => res?.data || res)
    );
  }

  getBandwidthAttribution(): Observable<BandwidthAttributionReport> {
    return this.api.get<any>('/admin/system/bandwidth-attribution').pipe(
      map(res => res?.data || res)
    );
  }

  setBandwidthQuotas(quotas: any): Observable<{ status: string; message: string }> {
    return this.api.post<any>('/admin/system/bandwidth-quotas', quotas).pipe(
      map(res => res?.data || res)
    );
  }

  getPIIAlerts(): Observable<PIISecurityAlert[]> {
    return this.api.get<any>('/admin/moderation/pii-alerts').pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  redactPIIAlert(alertId: string): Observable<{ alert_id: string; is_redacted: boolean; message: string }> {
    return this.api.post<any>(`/admin/moderation/pii-alerts/${alertId}/redact`, {}).pipe(
      map(res => res?.data || res)
    );
  }

  getSFUMeshTopology(): Observable<SFUMeshTopology> {
    return this.api.get<any>('/admin/system/sfu-mesh-topology').pipe(
      map(res => res?.data || res)
    );
  }

  triggerSFUMeshFailover(degradedNode: string, targetNode: string): Observable<{ status: string; message: string }> {
    return this.api.post<any>('/admin/system/sfu-mesh-failover', { degraded_node: degradedNode, target_node: targetNode }).pipe(
      map(res => res?.data || res)
    );
  }

  shadowLiveRoom(roomId: string): Observable<ShadowSessionResult> {
    return this.api.post<any>(`/admin/sessions-ops/rooms/${roomId}/shadow`, {}).pipe(
      map(res => res?.data || res)
    );
  }

  whisperToMentor(roomId: string, channel: string, message: string): Observable<WhisperDispatchResult> {
    return this.api.post<any>(`/admin/sessions-ops/rooms/${roomId}/whisper`, { channel, message }).pipe(
      map(res => res?.data || res)
    );
  }

  getSupervisorAudits(): Observable<SupervisorSessionAudit[]> {
    return this.api.get<any>('/admin/sessions-ops/supervisor/audit').pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  getEngagementVelocity(): Observable<EngagementVelocityReport> {
    return this.api.get<any>('/admin/analytics/engagement-velocity').pipe(
      map(res => res?.data || res)
    );
  }

  getEnterpriseSLAMetrics(): Observable<EnterpriseSLAMetrics> {
    return this.api.get<any>('/admin/enterprise/sla-metrics').pipe(
      map(res => res?.data || res)
    );
  }

  claimEnterpriseSLARefund(breachId: string, orgId?: string): Observable<SLARefundClaimResult> {
    return this.api.post<any>('/admin/enterprise/sla-claim', { breach_id: breachId, org_id: orgId }).pipe(
      map(res => res?.data || res)
    );
  }

  getCuratedClips(): Observable<CuratedVideoClip[]> {
    return this.api.get<any>('/admin/curriculum/clips').pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  extractVideoClip(sessionId: string, startTime: string, endTime: string, title: string): Observable<CuratedVideoClip> {
    return this.api.post<any>('/admin/curriculum/clips/extract', {
      session_id: sessionId,
      start_time: startTime,
      end_time: endTime,
      title
    }).pipe(
      map(res => res?.data || res)
    );
  }

  publishCuratedClip(clipId: string): Observable<{ clip_id: string; is_published: boolean; message: string }> {
    return this.api.post<any>(`/admin/curriculum/clips/${clipId}/publish`, {}).pipe(
      map(res => res?.data || res)
    );
  }

  getLivenessAudits(): Observable<BiometricLivenessAudit[]> {
    return this.api.get<any>('/admin/moderation/liveness-audits').pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  flagImpersonation(auditId: string): Observable<{ audit_id: string; status: string; message: string }> {
    return this.api.post<any>(`/admin/moderation/liveness-audits/${auditId}/flag-impersonation`, {}).pipe(
      map(res => res?.data || res)
    );
  }

  getWatermarkPolicy(): Observable<WatermarkPolicyConfig> {
    return this.api.get<any>('/admin/system/watermark-policy').pipe(
      map(res => res?.data || res)
    );
  }

  updateWatermarkPolicy(policy: Partial<WatermarkPolicyConfig>): Observable<{ status: string; message: string }> {
    return this.api.put<any>('/admin/system/watermark-policy', policy).pipe(
      map(res => res?.data || res)
    );
  }

  decodeWatermark(payload?: any): Observable<WatermarkDecodeResult> {
    return this.api.post<any>('/admin/system/watermark-decode', payload || {}).pipe(
      map(res => res?.data || res)
    );
  }

  getMultiTrackReplay(sessionId: string): Observable<MultiTrackSessionReplay> {
    return this.api.get<any>(`/admin/sessions-ops/rooms/${sessionId}/multi-track-replay`).pipe(
      map(res => res?.data || res)
    );
  }

  getCodecPolicies(): Observable<CodecPolicyProfile[]> {
    return this.api.get<any>('/admin/system/codec-policies').pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  updateCodecPolicy(policy: Partial<CodecPolicyProfile>): Observable<{ status: string; message: string }> {
    return this.api.put<any>('/admin/system/codec-policies', policy).pipe(
      map(res => res?.data || res)
    );
  }

  getTelephonyGatewayStatus(): Observable<TelephonyGatewayReport> {
    return this.api.get<any>('/admin/system/telephony-gateway').pipe(
      map(res => res?.data || res)
    );
  }

  dropTelephonyBridgeParticipant(legId: string): Observable<{ status: string; message: string }> {
    return this.api.delete<any>(`/admin/system/telephony-legs/${legId}`).pipe(
      map(res => res?.data || res)
    );
  }

  getTranslationSwitchboard(): Observable<TranslationSwitchboardReport> {
    return this.api.get<any>('/admin/sessions-ops/translation-switchboard').pipe(
      map(res => res?.data || res)
    );
  }

  dispatchTranslationBridge(sessionId: string, sourceLang: string, targetLang: string, voiceDubbing: boolean): Observable<{ status: string; message: string }> {
    return this.api.post<any>('/admin/sessions-ops/translation-dispatch', {
      session_id: sessionId,
      source_language: sourceLang,
      target_language: targetLang,
      voice_dubbing: voiceDubbing
    }).pipe(
      map(res => res?.data || res)
    );
  }

  getCancellationUnderwriting(): Observable<CancellationUnderwritingReport> {
    return this.api.get<any>('/admin/finance/cancellation-underwriting').pipe(
      map(res => res?.data || res)
    );
  }

  adjustMentorRollingReserve(mentorId: string, holdPercent: number, reason: string): Observable<{ status: string; message: string }> {
    return this.api.post<any>('/admin/finance/cancellation-reserve', {
      mentor_id: mentorId,
      hold_percent: holdPercent,
      reason
    }).pipe(
      map(res => res?.data || res)
    );
  }

  issueApologyVoucher(mentorId: string, menteeEmail: string, sessionId: string): Observable<ApologyVoucherResult> {
    return this.api.post<any>('/admin/finance/cancellation-apology-voucher', {
      mentor_id: mentorId,
      mentee_email: menteeEmail,
      session_id: sessionId
    }).pipe(
      map(res => res?.data || res)
    );
  }

  getEnterpriseBranding(): Observable<EnterpriseWhiteLabelBranding[]> {
    return this.api.get<any>('/admin/enterprise/branding').pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  updateEnterpriseBranding(branding: Partial<EnterpriseWhiteLabelBranding>): Observable<{ status: string; message: string }> {
    return this.api.put<any>('/admin/enterprise/branding', branding).pipe(
      map(res => res?.data || res)
    );
  }

  getPageSections(pageKey: string): Observable<import('../../domain/models/marketing.model').PageSection[]> {
    return this.api.get<any>(`/admin/pages/${pageKey}/sections`).pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  updatePageSection(pageKey: string, sectionKey: string, payload: Partial<import('../../domain/models/marketing.model').PageSection>): Observable<import('../../domain/models/marketing.model').PageSection> {
    return this.api.put<any>(`/admin/pages/${pageKey}/sections/${sectionKey}`, payload).pipe(
      map(res => res?.data || res)
    );
  }

  resetPageSections(pageKey: string): Observable<{ message: string }> {
    return this.api.post<any>(`/admin/pages/${pageKey}/reset`, {}).pipe(
      map(res => res?.data || res)
    );
  }

  listSubscriptionPlans(activeOnly = false): Observable<SubscriptionPlan[]> {
    return this.api.get<any>(`/admin/subscriptions/plans${activeOnly ? '?active=true' : ''}`).pipe(
      map(res => Array.isArray(res?.data) ? res.data : (Array.isArray(res) ? res : []))
    );
  }

  createSubscriptionPlan(req: CreateSubscriptionPlanRequest): Observable<SubscriptionPlan> {
    return this.api.post<any>('/admin/subscriptions/plans', req).pipe(
      map(res => res?.data || res)
    );
  }

  toggleSubscriptionPlanStatus(id: string, isActive: boolean): Observable<SubscriptionPlan> {
    return this.api.patch<any>(`/admin/subscriptions/plans/${id}/status`, { is_active: isActive }).pipe(
      map(res => res?.data || res)
    );
  }
}


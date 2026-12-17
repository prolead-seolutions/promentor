import { Injectable, inject, signal, computed } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { tap } from 'rxjs/operators';
import { environment } from '../../../environments/environment';
import { AdminRepository } from '../domain/repositories/admin.repository';
import {
  AdminStats,
  AdminUserSummary,
  AdminUserDetail,
  AuditLogEntry,
  PlatformFinancialOverview,
  SystemHealthReport,
  FeatureFlag,
  FraudAlert,
  MentorApplication,
  OutboxEvent,
  SystemBackup,
  AdminRole,
  ContentModerationItem,
  MarketingCampaign,
  LiveSessionRoom,
  SupplyDemandImbalance,
  AIPromptConfig,
  AITokenUsage,
  EnterpriseOrg,
  AdminMasterclass,
  RoadmapTemplate,
  WebhookSubscription,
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
} from '../domain/models/admin.model';

@Injectable({ providedIn: 'root' })
export class AdminStore {
  private readonly http = inject(HttpClient);
  private readonly adminRepo = inject(AdminRepository);

  // Authenticated Admin State
  readonly adminEmail = signal('admin@promentor.io');
  readonly isAuthenticated = signal(false);
  readonly token = signal<string>('');

  // Live Metric Signals
  readonly stats = signal<AdminStats>({
    totalUsers: 0,
    totalMentors: 0,
    totalMentees: 0,
    totalSessions: 0,
    activeDisputes: 0,
    totalEscrowHeldCents: 0
  });

  readonly financials = signal<PlatformFinancialOverview>({
    totalEscrowCents: 0,
    pendingPayoutsCents: 0,
    monthlyVolumeCents: 0,
    netRevenueCents: 0,
    currency: 'USD'
  });

  readonly systemHealth = signal<SystemHealthReport>({
    status: 'healthy',
    dbLatencyMs: 0,
    uptimeSeconds: 0,
    activeWorkers: 1,
    pendingOutboxCount: 0,
    version: 'v2.4.0'
  });

  readonly users = signal<AdminUserSummary[]>([]);
  readonly usersTotal = signal<number>(0);
  readonly auditLogs = signal<AuditLogEntry[]>([]);
  readonly featureFlags = signal<FeatureFlag[]>([]);
  readonly fraudAlerts = signal<FraudAlert[]>([]);
  readonly mentorApplications = signal<MentorApplication[]>([]);
  readonly outboxEvents = signal<OutboxEvent[]>([]);
  readonly systemBackups = signal<SystemBackup[]>([]);
  readonly adminRoles = signal<AdminRole[]>([]);
  readonly contentModeration = signal<ContentModerationItem[]>([]);
  readonly marketingCampaigns = signal<MarketingCampaign[]>([]);
  readonly liveRooms = signal<LiveSessionRoom[]>([]);
  readonly liquidityMetrics = signal<SupplyDemandImbalance[]>([]);
  readonly aiPrompts = signal<AIPromptConfig[]>([]);
  readonly aiUsage = signal<AITokenUsage[]>([]);
  readonly enterpriseOrgs = signal<EnterpriseOrg[]>([]);
  readonly masterclasses = signal<AdminMasterclass[]>([]);
  readonly discussions = signal<any[]>([]);
  readonly roadmaps = signal<RoadmapTemplate[]>([]);
  readonly webhooks = signal<WebhookSubscription[]>([]);
  readonly coupons = signal<any[]>([]);
  readonly callQuality = signal<import('../domain/models').CallQualityPlatformMetrics | null>(null);
  readonly webhookAudits = signal<import('../domain/models').WebhookAuditLogEntry[]>([]);
  readonly disputes = signal<any[]>([]);
  readonly mentorQualityMetrics = signal<import('../domain/models').MentorQualityMetrics | null>(null);
  readonly ragDocuments = signal<import('../domain/models').RAGDocument[]>([]);
  readonly taxReport = signal<import('../domain/models').TaxReportSummary | null>(null);
  readonly sessionTelemetry = signal<SessionTelemetryDetails | null>(null);
  readonly sessionRecordings = signal<SessionRecordingItem[]>([]);
  readonly meetingIntelligence = signal<MeetingIntelligence | null>(null);
  readonly mentorReliability = signal<MentorReliabilityScorecard[]>([]);
  readonly availablePermissions = signal<string[]>([]);
  readonly conversionFunnel = signal<ConversionFunnelReport | null>(null);
  readonly sessionWhiteboard = signal<SessionWhiteboardArtifacts | null>(null);
  readonly flaggedMessages = signal<FlaggedDirectMessage[]>([]);
  readonly waitlistDemand = signal<WaitlistDemandReport | null>(null);
  readonly sfuGatewayMetrics = signal<SFUGatewayMetrics | null>(null);
  readonly breakoutSession = signal<MasterclassBreakoutSession | null>(null);
  readonly enterpriseCohorts = signal<EnterpriseCohort[]>([]);
  readonly corporateInvoices = signal<CorporateInvoice[]>([]);
  readonly coachBenchmarkResult = signal<AICoachBenchmarkResult | null>(null);
  readonly isBenchmarking = signal<boolean>(false);
  readonly instantRadar = signal<InstantMatchRadar | null>(null);
  readonly commissionTiersOverview = signal<CommissionTiersOverview | null>(null);
  readonly selectedSkillTree = signal<RoadmapSkillTree | null>(null);
  readonly chaosSimulationResult = signal<ChaosSimulationResult | null>(null);
  readonly isSimulatingChaos = signal<boolean>(false);
  readonly scimSyncLogs = signal<SCIMSyncLog[]>([]);
  readonly scimDirectoryDrift = signal<SCIMDirectoryDriftItem[]>([]);
  readonly chargebackDisputes = signal<ChargebackDispute[]>([]);
  readonly activeDisputePackage = signal<ChargebackEvidencePackage | null>(null);
  readonly isPackagingEvidence = signal<boolean>(false);
  readonly rankingWeights = signal<RankingWeightConfig | null>(null);
  readonly rankingSimulationResults = signal<MentorRankingSimulationResult[]>([]);
  readonly isSimulatingRanking = signal<boolean>(false);
  readonly bandwidthAttribution = signal<BandwidthAttributionReport | null>(null);
  readonly piiAlerts = signal<PIISecurityAlert[]>([]);
  readonly sfuMeshTopology = signal<SFUMeshTopology | null>(null);
  readonly supervisorAudits = signal<SupervisorSessionAudit[]>([]);
  readonly engagementVelocity = signal<EngagementVelocityReport | null>(null);
  readonly enterpriseSLAMetrics = signal<EnterpriseSLAMetrics | null>(null);
  readonly curatedClips = signal<CuratedVideoClip[]>([]);
  readonly livenessAudits = signal<BiometricLivenessAudit[]>([]);
  readonly watermarkPolicy = signal<WatermarkPolicyConfig | null>(null);
  readonly decodedWatermarkResult = signal<WatermarkDecodeResult | null>(null);
  readonly multiTrackReplay = signal<MultiTrackSessionReplay | null>(null);
  readonly codecPolicies = signal<CodecPolicyProfile[]>([]);
  readonly telephonyGateway = signal<TelephonyGatewayReport | null>(null);
  readonly translationSwitchboard = signal<TranslationSwitchboardReport | null>(null);
  readonly cancellationUnderwriting = signal<CancellationUnderwritingReport | null>(null);
  readonly enterpriseBranding = signal<EnterpriseWhiteLabelBranding[]>([]);
  readonly subscriptionPlans = signal<SubscriptionPlan[]>([]);
  readonly isCreatingPlan = signal<boolean>(false);
  readonly loading = signal(false);

  readonly pendingApplicationsCount = computed(() => {
    return this.mentorApplications().filter(a => a.status === 'pending').length;
  });

  constructor() {
    this.initAdminAuth();
  }

  initAdminAuth(): void {
    let email = 'admin@promentor.io';
    try {
      const stored = localStorage.getItem('pm_admin_email');
      if (stored) email = stored;
    } catch {}
    this.adminEmail.set(email);

    let savedToken: string | null = null;
    try {
      savedToken = localStorage.getItem('pm_admin_token');
    } catch {}

    const isMock = !savedToken || savedToken.startsWith('pm_mock_') || savedToken.split('.').length !== 3;

    if (savedToken && !isMock) {
      this.token.set(savedToken);
      this.isAuthenticated.set(true);
      this.refreshAll();
    } else {
      this.isAuthenticated.set(false);
    }
  }

  logout(): void {
    try {
      localStorage.removeItem('pm_admin_token');
      localStorage.removeItem('pm_admin_email');
    } catch {}
    this.token.set('');
    this.isAuthenticated.set(false);
  }

  refreshAll(): void {
    this.loading.set(true);

    this.adminRepo.getStats().subscribe({
      next: s => this.stats.set(s),
      error: () => {}
    });

    this.loadFinancials();

    this.adminRepo.getSystemHealth().subscribe({
      next: h => this.systemHealth.set(h),
      error: () => {}
    });

    this.loadUsers();
    this.loadAuditLogs();
    this.loadFeatureFlags();
    this.loadMentorApplications();
    this.loadFraudAlerts();
    this.loadOutboxEvents();
    this.loadSystemBackups();
    this.loadCampaigns();
    this.loadModeration();
    this.loadLiveRooms();
    this.loadLiquidityMetrics();
    this.loadAIPrompts();
    this.loadAIUsage();
    this.loadEnterpriseOrgs();
    this.loadMasterclasses();
    this.loadDiscussions();
    this.loadRoadmaps();
    this.loadWebhooks();
    this.loadCallQuality();
    this.loadWebhookAudits();
    this.loadDisputes();
    this.loadRAGDocuments();
    this.loadTaxReport();
    this.loadSubscriptionPlans();
  }

  loadFinancials(): void {
    this.adminRepo.getFinancialOverview().subscribe({
      next: f => this.financials.set(f),
      error: () => {}
    });
  }

  loadLiveRooms(): void {
    this.adminRepo.getLiveRooms().subscribe({
      next: r => this.liveRooms.set(r || []),
      error: () => {}
    });
  }

  loadLiquidityMetrics(): void {
    this.adminRepo.getLiquidityMetrics().subscribe({
      next: m => this.liquidityMetrics.set(m || []),
      error: () => {}
    });
  }

  loadAIPrompts(): void {
    this.adminRepo.getPrompts().subscribe({
      next: p => this.aiPrompts.set(p || []),
      error: () => {}
    });
  }

  loadAIUsage(): void {
    this.adminRepo.getAIUsage().subscribe({
      next: u => this.aiUsage.set(u || []),
      error: () => {}
    });
  }

  loadEnterpriseOrgs(): void {
    this.adminRepo.getOrganizations().subscribe({
      next: o => this.enterpriseOrgs.set(o || []),
      error: () => {}
    });
  }

  loadMasterclasses(): void {
    this.adminRepo.getMasterclasses().subscribe({
      next: m => this.masterclasses.set(m || []),
      error: () => {}
    });
  }

  loadDiscussions(): void {
    this.adminRepo.getDiscussions().subscribe({
      next: d => this.discussions.set(d || []),
      error: () => {}
    });
  }

  loadRoadmaps(): void {
    this.adminRepo.getRoadmaps().subscribe({
      next: rm => this.roadmaps.set(rm || []),
      error: () => {}
    });
  }

  loadWebhooks(): void {
    this.adminRepo.getWebhooks().subscribe({
      next: w => this.webhooks.set(w || []),
      error: () => {}
    });
  }

  loadCallQuality(): void {
    this.adminRepo.getCallQualityMetrics().subscribe({
      next: q => this.callQuality.set(q),
      error: () => {}
    });
  }

  loadWebhookAudits(source?: string): void {
    this.adminRepo.getWebhookAuditLogs(source).subscribe({
      next: res => this.webhookAudits.set(res?.events || []),
      error: () => {}
    });
  }

  loadDisputes(status?: string): void {
    this.adminRepo.getDisputes(status).subscribe({
      next: d => this.disputes.set(d || []),
      error: () => {}
    });
  }

  loadMentorQuality(mentorId: string): void {
    this.adminRepo.getMentorQualityMetrics(mentorId).subscribe({
      next: m => this.mentorQualityMetrics.set(m),
      error: () => {}
    });
  }

  rescueSession(roomId: string, targetMentorId?: string, cb?: (res: any) => void): void {
    this.adminRepo.rescueSession(roomId, targetMentorId).subscribe({
      next: res => {
        this.loadLiveRooms();
        if (cb) cb(res);
      },
      error: err => {
        if (cb) cb({ success: false, message: err?.message || 'Rescue failed' });
      }
    });
  }

  arbitrateDispute(disputeId: string, ruling: string, refundCents: number, cb?: (res: any) => void): void {
    this.adminRepo.arbitrateDispute(disputeId, ruling, refundCents).subscribe({
      next: res => {
        this.loadDisputes();
        this.loadFinancials();
        if (cb) cb(res);
      },
      error: err => {
        if (cb) cb({ success: false, message: err?.message || 'Arbitration failed' });
      }
    });
  }

  loadCoupons(): void {
    this.adminRepo.getCoupons().subscribe({
      next: c => this.coupons.set(c || []),
      error: () => {}
    });
  }

  loadTaxReport(year = 2026): void {
    this.adminRepo.getTaxReport(year).subscribe({
      next: r => this.taxReport.set(r),
      error: () => {}
    });
  }

  loadRAGDocuments(): void {
    this.adminRepo.listRAGDocuments().subscribe({
      next: docs => this.ragDocuments.set(docs || []),
      error: () => {}
    });
  }

  ingestRAGDocument(title: string, content: string, cb?: (res: any) => void): void {
    this.adminRepo.ingestRAGDocument(title, content).subscribe({
      next: res => {
        this.loadRAGDocuments();
        if (cb) cb(res);
      },
      error: err => {
        if (cb) cb({ success: false, message: err?.message || 'Ingestion failed' });
      }
    });
  }

  moderateLiveSession(roomId: string, action: string, peerId?: string, announcement?: string, cb?: (res: any) => void): void {
    this.adminRepo.moderateLiveSession(roomId, action, peerId, announcement).subscribe({
      next: res => {
        if (cb) cb(res);
      },
      error: err => {
        if (cb) cb({ success: false, message: err?.message || 'Moderation failed' });
      }
    });
  }

  loadUsers(role?: string, page = 1, query = ''): void {
    this.adminRepo.listUsers(role, page, query).subscribe({
      next: res => {
        this.users.set(res.users || []);
        this.usersTotal.set(res.total || 0);
      },
      error: () => {}
    });
  }

  getUserDetail(userId: string): Observable<AdminUserDetail> {
    return this.adminRepo.getUserDetail(userId);
  }

  verifyUserEmail(userId: string): Observable<{ emailVerifiedAt: string }> {
    return this.adminRepo.verifyUserEmail(userId).pipe(
      tap(res => this.users.update(list => list.map(u => u.id === userId ? { ...u, emailVerifiedAt: res.emailVerifiedAt } : u)))
    );
  }

  loadAuditLogs(): void {
    this.adminRepo.getAuditLogs().subscribe({
      next: logs => this.auditLogs.set(logs || []),
      error: () => {}
    });
  }

  loadFraudAlerts(): void {
    this.adminRepo.getFraudAlerts().subscribe({
      next: alerts => this.fraudAlerts.set(alerts || []),
      error: () => {}
    });
  }

  loadMentorApplications(status?: string): void {
    this.adminRepo.getMentorApplications(status).subscribe({
      next: apps => this.mentorApplications.set(apps || []),
      error: () => {}
    });
  }

  reviewMentorApplication(
    id: string,
    status: 'approved' | 'rejected' | 'pending',
    note?: string,
    onSuccess?: () => void,
    onError?: () => void
  ): void {
    this.adminRepo.reviewMentorApplication(id, status, note).subscribe({
      next: () => {
        this.mentorApplications.update(list => list.map(a => a.id === id ? { ...a, status, review_note: note } : a));
        if (status === 'approved') this.loadUsers();
        onSuccess?.();
      },
      error: () => onError?.()
    });
  }

  approveMentorApplication(id: string, note?: string, onSuccess?: () => void, onError?: () => void): void {
    this.reviewMentorApplication(id, 'approved', note, onSuccess, onError);
  }

  rejectMentorApplication(id: string, note?: string, onSuccess?: () => void, onError?: () => void): void {
    this.reviewMentorApplication(id, 'rejected', note, onSuccess, onError);
  }

  loadFeatureFlags(): void {
    this.adminRepo.getFeatureFlags().subscribe({
      next: flags => {
        if (flags && flags.length > 0) {
          this.featureFlags.set(flags);
        } else {
          // Default platform flags
          this.featureFlags.set([
            { key: 'ai_vector_search', description: 'Enable pgvector cosine similarity matching for mentors', enabled: true, rolloutPercentage: 100 },
            { key: 'instant_booking', description: 'Allow direct calendar auto-confirmation without prior mentor approval', enabled: true, rolloutPercentage: 100 },
            { key: 'escrow_auto_release', description: 'Auto-release escrow payout 24h after verified session completion', enabled: true, rolloutPercentage: 100 },
            { key: 'enterprise_scim_sync', description: 'SCIM 2.0 automatic user provisioning via Okta/Azure AD', enabled: true, rolloutPercentage: 80 }
          ]);
        }
      },
      error: () => {}
    });
  }

  loadOutboxEvents(): void {
    this.adminRepo.getOutboxEvents().subscribe({
      next: events => this.outboxEvents.set(events || []),
      error: () => {}
    });
  }

  retryOutbox(id: string): void {
    this.adminRepo.retryOutboxEvent(id).subscribe({
      next: () => this.loadOutboxEvents()
    });
  }

  purgeDLQ(): void {
    this.adminRepo.purgeDeadLetter().subscribe({
      next: () => this.loadOutboxEvents()
    });
  }

  loadSystemBackups(): void {
    this.adminRepo.getSystemBackups().subscribe({
      next: backups => this.systemBackups.set(backups || []),
      error: () => {}
    });
  }

  triggerBackup(): void {
    this.adminRepo.triggerSystemBackup().subscribe({
      next: res => {
        this.systemBackups.update(list => [
          {
            id: res.filename,
            filename: res.filename,
            sizeBytes: 2450820,
            status: 'completed',
            createdAt: new Date().toISOString()
          },
          ...list
        ]);
      }
    });
  }

  purgeCache(key?: string): void {
    this.adminRepo.purgeCache(key).subscribe();
  }

  loadCampaigns(): void {
    this.adminRepo.getCampaigns().subscribe({
      next: c => this.marketingCampaigns.set(c || []),
      error: () => {}
    });
  }

  loadModeration(): void {
    this.adminRepo.getContentModerationQueue().subscribe({
      next: m => this.contentModeration.set(m || []),
      error: () => {}
    });
  }

  moderateContent(id: string, action: 'approve' | 'remove'): void {
    this.adminRepo.moderateContent(id, action).subscribe({
      next: () => {
        this.contentModeration.update(list => list.map(c => c.id === id ? { ...c, status: action === 'approve' ? 'approved' : 'removed' } : c));
      }
    });
  }

  toggleMentorApproval(mentorId: string, currentStatus: boolean): void {
    this.adminRepo.verifyMentor(mentorId, !currentStatus).subscribe({
      next: () => {
        this.users.update(list => list.map(u => u.id === mentorId ? { ...u, isMentorApproved: !currentStatus } : u));
        this.loadUsers();
      }
    });
  }

  toggleUserActive(userId: string, currentStatus: boolean): void {
    this.adminRepo.toggleUserStatus(userId, !currentStatus).subscribe({
      next: () => {
        this.users.update(list => list.map(u => u.id === userId ? { ...u, isActive: !currentStatus } : u));
      }
    });
  }

  toggleFeatureFlag(key: string, enabled: boolean): void {
    this.adminRepo.setFeatureFlag(key, enabled).subscribe({
      next: () => {
        this.featureFlags.update(list => list.map(f => f.key === key ? { ...f, enabled } : f));
      }
    });
  }

  processBatchPayouts(): void {
    this.adminRepo.batchProcessPayouts().subscribe({
      next: () => {
        this.financials.update(f => ({ ...f, pendingPayoutsCents: 0 }));
      }
    });
  }

  releaseEscrow(sessionId: string): void {
    this.adminRepo.releaseEscrow(sessionId).subscribe({
      next: () => {
        this.refreshAll();
      }
    });
  }

  refundEscrow(sessionId: string): void {
    this.adminRepo.refundEscrow(sessionId).subscribe({
      next: () => {
        this.refreshAll();
      }
    });
  }

  impersonateUser(userId: string): Observable<{ token: string }> {
    return this.adminRepo.impersonateUser(userId);
  }

  revokeSessions(userId: string): Observable<{ success: boolean }> {
    return this.adminRepo.revokeSessions(userId);
  }

  forcePasswordReset(userId: string): Observable<{ success: boolean }> {
    return this.adminRepo.forcePasswordReset(userId);
  }

  shadowbanUser(userId: string, isShadowbanned: boolean): Observable<{ success: boolean }> {
    return this.adminRepo.shadowbanUser(userId, isShadowbanned);
  }

  updateMentorCommission(mentorId: string, rate: number): Observable<{ success: boolean }> {
    return this.adminRepo.updateMentorCommission(mentorId, rate);
  }

  issueUserStrike(userId: string, reason: string, severity?: string): Observable<{ success: boolean }> {
    return this.adminRepo.issueStrike(userId, reason, severity);
  }

  assignUserRole(userId: string, role: string): Observable<{ success: boolean }> {
    return this.adminRepo.assignUserRole(userId, role);
  }

  loadSessionTelemetry(sessionId: string): void {
    this.sessionTelemetry.set(null);
    this.adminRepo.getSessionTelemetry(sessionId).subscribe({
      next: data => this.sessionTelemetry.set(data),
      error: () => this.sessionTelemetry.set(null)
    });
  }

  loadSessionRecordings(): void {
    this.adminRepo.getSessionRecordings().subscribe({
      next: list => this.sessionRecordings.set(list),
      error: () => this.sessionRecordings.set([])
    });
  }

  loadMeetingIntelligence(sessionId: string): void {
    this.meetingIntelligence.set(null);
    this.adminRepo.getMeetingIntelligence(sessionId).subscribe({
      next: data => this.meetingIntelligence.set(data),
      error: () => this.meetingIntelligence.set(null)
    });
  }

  loadMentorReliability(): void {
    this.adminRepo.getMentorReliability().subscribe({
      next: list => this.mentorReliability.set(list),
      error: () => this.mentorReliability.set([])
    });
  }

  loadRolesAndPermissions(): void {
    this.adminRepo.listRoles().subscribe({
      next: roles => this.adminRoles.set(roles)
    });
    this.adminRepo.listPermissions().subscribe({
      next: perms => this.availablePermissions.set(perms)
    });
  }

  createAdminRole(role: Partial<AdminRole>, cb?: () => void): void {
    this.adminRepo.createRole(role).subscribe({
      next: newRole => {
        this.adminRoles.update(list => [...list, newRole]);
        if (cb) cb();
      }
    });
  }

  deleteAdminRole(roleId: string, cb?: () => void): void {
    this.adminRepo.deleteRole(roleId).subscribe({
      next: () => {
        this.adminRoles.update(list => list.filter(r => r.id !== roleId));
        if (cb) cb();
      }
    });
  }

  replayDeadLetterWebhook(eventId: string, targetUrl: string, cb?: (res: any) => void): void {
    this.adminRepo.replayDeadLetterWebhook(eventId, targetUrl).subscribe({
      next: res => {
        if (cb) cb(res);
      },
      error: err => {
        if (cb) cb({ status: 'error', message: err?.message || 'Replay failed' });
      }
    });
  }

  loadConversionFunnel(): void {
    this.adminRepo.getConversionFunnel().subscribe({
      next: report => this.conversionFunnel.set(report),
      error: () => this.conversionFunnel.set(null)
    });
  }

  loadSessionWhiteboard(sessionId: string): void {
    this.sessionWhiteboard.set(null);
    this.adminRepo.getSessionWhiteboardArtifacts(sessionId).subscribe({
      next: artifacts => this.sessionWhiteboard.set(artifacts),
      error: () => this.sessionWhiteboard.set(null)
    });
  }

  loadFlaggedMessages(): void {
    this.adminRepo.getFlaggedDirectMessages().subscribe({
      next: list => this.flaggedMessages.set(list),
      error: () => this.flaggedMessages.set([])
    });
  }

  resolveFlaggedMessage(id: string, action: string, cb?: () => void): void {
    this.adminRepo.resolveFlaggedDirectMessage(id, action).subscribe({
      next: () => {
        this.flaggedMessages.update(list => list.filter(m => m.id !== id));
        if (cb) cb();
      }
    });
  }

  loadWaitlistDemand(): void {
    this.adminRepo.getMarketplaceWaitlistDemand().subscribe({
      next: report => this.waitlistDemand.set(report),
      error: () => this.waitlistDemand.set(null)
    });
  }

  loadSFUGatewayMetrics(): void {
    this.adminRepo.getSFUGatewayMetrics().subscribe({
      next: metrics => this.sfuGatewayMetrics.set(metrics),
      error: () => this.sfuGatewayMetrics.set(null)
    });
  }

  createMasterclassBreakouts(mcId: string, count: number, duration: number, cb?: (res: MasterclassBreakoutSession) => void): void {
    this.adminRepo.createMasterclassBreakouts(mcId, count, duration).subscribe({
      next: session => {
        this.breakoutSession.set(session);
        if (cb) cb(session);
      }
    });
  }

  loadEnterpriseCohorts(): void {
    this.adminRepo.getEnterpriseCohorts().subscribe({
      next: cohorts => this.enterpriseCohorts.set(cohorts),
      error: () => this.enterpriseCohorts.set([])
    });
  }

  createEnterpriseCohort(payload: { name: string; sponsor_name: string; scholars_count: number; monthly_stipend_cents: number }, cb?: () => void): void {
    this.adminRepo.createEnterpriseCohort(payload).subscribe({
      next: created => {
        this.enterpriseCohorts.update(list => [created, ...list]);
        if (cb) cb();
      }
    });
  }

  loadCorporateInvoices(): void {
    this.adminRepo.getCorporateInvoices().subscribe({
      next: invoices => this.corporateInvoices.set(invoices),
      error: () => this.corporateInvoices.set([])
    });
  }

  runCoachBenchmark(scenario: string, promptId?: string, cb?: () => void): void {
    this.isBenchmarking.set(true);
    this.adminRepo.runAICoachBenchmark(scenario, promptId).subscribe({
      next: result => {
        this.coachBenchmarkResult.set(result);
        this.isBenchmarking.set(false);
        if (cb) cb();
      },
      error: () => this.isBenchmarking.set(false)
    });
  }

  loadInstantRadar(): void {
    this.adminRepo.getInstantMatchRadar().subscribe({
      next: radar => this.instantRadar.set(radar),
      error: () => this.instantRadar.set(null)
    });
  }

  dispatchInstantMatch(menteeId: string, mentorId: string, cb?: (res: any) => void): void {
    this.adminRepo.dispatchInstantMatch(menteeId, mentorId).subscribe({
      next: res => {
        this.instantRadar.update(curr => {
          if (!curr) return null;
          return {
            ...curr,
            queue: curr.queue.filter(q => q.mentee_id !== menteeId),
            online_standby_mentors: curr.online_standby_mentors.filter(m => m.id !== mentorId),
            active_queue_count: Math.max(0, curr.active_queue_count - 1)
          };
        });
        if (cb) cb(res);
      }
    });
  }

  loadCommissionTiers(): void {
    this.adminRepo.getCommissionTiers().subscribe({
      next: overview => this.commissionTiersOverview.set(overview),
      error: () => this.commissionTiersOverview.set(null)
    });
  }

  updateCommissionTiers(tiers: CommissionTier[], schedules: SurgeSchedule[], cb?: () => void): void {
    this.adminRepo.updateCommissionTiers(tiers, schedules).subscribe({
      next: () => {
        this.loadCommissionTiers();
        if (cb) cb();
      }
    });
  }

  loadRoadmapSkillTree(roadmapId: string): void {
    this.selectedSkillTree.set(null);
    this.adminRepo.getRoadmapSkillTree(roadmapId).subscribe({
      next: tree => this.selectedSkillTree.set(tree),
      error: () => this.selectedSkillTree.set(null)
    });
  }

  runChaosSimulation(packetLoss: number, jitter: number, bandwidth: number, cb?: () => void): void {
    this.isSimulatingChaos.set(true);
    this.adminRepo.simulateNetworkChaos(packetLoss, jitter, bandwidth).subscribe({
      next: result => {
        this.chaosSimulationResult.set(result);
        this.isSimulatingChaos.set(false);
        if (cb) cb();
      },
      error: () => this.isSimulatingChaos.set(false)
    });
  }

  loadSCIMSyncLogs(): void {
    this.adminRepo.getSCIMSyncLogs().subscribe({
      next: logs => this.scimSyncLogs.set(logs),
      error: () => this.scimSyncLogs.set([])
    });
  }

  deprovisionSCIMUser(email: string, orgId?: string, cb?: (res: any) => void): void {
    this.adminRepo.deprovisionSCIMUser(email, orgId).subscribe({
      next: res => {
        this.scimDirectoryDrift.update(list => list.filter(d => d.email !== email));
        this.loadSCIMSyncLogs();
        if (cb) cb(res);
      }
    });
  }

  loadSCIMDirectoryDrift(): void {
    this.adminRepo.getSCIMDirectoryDrift().subscribe({
      next: drift => this.scimDirectoryDrift.set(drift),
      error: () => this.scimDirectoryDrift.set([])
    });
  }

  loadChargebackDisputes(): void {
    this.adminRepo.getChargebackDisputes().subscribe({
      next: list => this.chargebackDisputes.set(list),
      error: () => this.chargebackDisputes.set([])
    });
  }

  packageDisputeEvidence(id: string, cb?: (pkg: ChargebackEvidencePackage) => void): void {
    this.isPackagingEvidence.set(true);
    this.adminRepo.packageDisputeEvidence(id).subscribe({
      next: pkg => {
        this.activeDisputePackage.set(pkg);
        this.isPackagingEvidence.set(false);
        if (cb) cb(pkg);
      },
      error: () => this.isPackagingEvidence.set(false)
    });
  }

  submitStripeDispute(id: string, cb?: (res: any) => void): void {
    this.adminRepo.submitStripeDispute(id).subscribe({
      next: res => {
        this.chargebackDisputes.update(list =>
          list.map(d => d.id === id ? { ...d, status: 'under_review' } : d)
        );
        if (cb) cb(res);
      }
    });
  }

  loadRankingWeights(): void {
    this.adminRepo.getMarketplaceRankingWeights().subscribe({
      next: weights => this.rankingWeights.set(weights),
      error: () => this.rankingWeights.set(null)
    });
  }

  updateRankingWeights(weights: Partial<RankingWeightConfig>, cb?: () => void): void {
    this.adminRepo.updateMarketplaceRankingWeights(weights).subscribe({
      next: () => {
        this.loadRankingWeights();
        if (cb) cb();
      }
    });
  }

  simulateRanking(query: string): void {
    this.isSimulatingRanking.set(true);
    this.adminRepo.simulateMarketplaceRanking(query).subscribe({
      next: results => {
        this.rankingSimulationResults.set(results);
        this.isSimulatingRanking.set(false);
      },
      error: () => this.isSimulatingRanking.set(false)
    });
  }

  setMentorProbation(mentorId: string, probation: boolean, reason: string, cb?: () => void): void {
    this.adminRepo.setMentorProbation(mentorId, probation, reason).subscribe({
      next: () => {
        this.rankingSimulationResults.update(list =>
          list.map(m => m.mentor_id === mentorId ? { ...m, probation, probation_reason: reason } : m)
        );
        if (cb) cb();
      }
    });
  }

  loadBandwidthAttribution(): void {
    this.adminRepo.getBandwidthAttribution().subscribe({
      next: report => this.bandwidthAttribution.set(report),
      error: () => this.bandwidthAttribution.set(null)
    });
  }

  setBandwidthQuotas(quotas: any, cb?: () => void): void {
    this.adminRepo.setBandwidthQuotas(quotas).subscribe({
      next: () => {
        this.loadBandwidthAttribution();
        if (cb) cb();
      }
    });
  }

  loadPIIAlerts(): void {
    this.adminRepo.getPIIAlerts().subscribe({
      next: alerts => this.piiAlerts.set(alerts),
      error: () => this.piiAlerts.set([])
    });
  }

  redactPIIAlert(id: string, cb?: () => void): void {
    this.adminRepo.redactPIIAlert(id).subscribe({
      next: () => {
        this.piiAlerts.update(list =>
          list.map(a => a.id === id ? { ...a, is_redacted: true, recording_purged: true } : a)
        );
        if (cb) cb();
      }
    });
  }

  loadSFUMeshTopology(): void {
    this.adminRepo.getSFUMeshTopology().subscribe({
      next: topo => this.sfuMeshTopology.set(topo),
      error: () => this.sfuMeshTopology.set(null)
    });
  }

  triggerSFUMeshFailover(degraded: string, target: string, cb?: () => void): void {
    this.adminRepo.triggerSFUMeshFailover(degraded, target).subscribe({
      next: () => {
        this.loadSFUMeshTopology();
        if (cb) cb();
      }
    });
  }

  loadSupervisorAudits(): void {
    this.adminRepo.getSupervisorAudits().subscribe({
      next: audits => this.supervisorAudits.set(audits),
      error: () => this.supervisorAudits.set([])
    });
  }

  shadowLiveRoom(roomId: string, cb?: (res: ShadowSessionResult) => void): void {
    this.adminRepo.shadowLiveRoom(roomId).subscribe({
      next: res => {
        if (cb) cb(res);
      }
    });
  }

  whisperToMentor(roomId: string, channel: string, message: string, cb?: (res: WhisperDispatchResult) => void): void {
    this.adminRepo.whisperToMentor(roomId, channel, message).subscribe({
      next: res => {
        this.loadSupervisorAudits();
        if (cb) cb(res);
      }
    });
  }

  loadEngagementVelocity(): void {
    this.adminRepo.getEngagementVelocity().subscribe({
      next: data => this.engagementVelocity.set(data),
      error: () => this.engagementVelocity.set(null)
    });
  }

  loadEnterpriseSLAMetrics(): void {
    this.adminRepo.getEnterpriseSLAMetrics().subscribe({
      next: data => this.enterpriseSLAMetrics.set(data),
      error: () => this.enterpriseSLAMetrics.set(null)
    });
  }

  claimEnterpriseSLARefund(breachId: string, orgId?: string, cb?: (res: SLARefundClaimResult) => void): void {
    this.adminRepo.claimEnterpriseSLARefund(breachId, orgId).subscribe({
      next: res => {
        this.enterpriseSLAMetrics.update(m => {
          if (!m) return m;
          return {
            ...m,
            breaches: m.breaches.map(b => b.id === breachId ? { ...b, auto_credited: true, status: 'settled', refund_credited_at: res.credited_at } : b)
          };
        });
        if (cb) cb(res);
      }
    });
  }

  loadCuratedClips(): void {
    this.adminRepo.getCuratedClips().subscribe({
      next: clips => this.curatedClips.set(clips),
      error: () => this.curatedClips.set([])
    });
  }

  extractVideoClip(sessionId: string, startTime: string, endTime: string, title: string, cb?: (clip: CuratedVideoClip) => void): void {
    this.adminRepo.extractVideoClip(sessionId, startTime, endTime, title).subscribe({
      next: clip => {
        this.curatedClips.update(list => [clip, ...list]);
        if (cb) cb(clip);
      }
    });
  }

  publishCuratedClip(clipId: string, cb?: () => void): void {
    this.adminRepo.publishCuratedClip(clipId).subscribe({
      next: () => {
        this.curatedClips.update(list =>
          list.map(c => c.id === clipId ? { ...c, is_published: true } : c)
        );
        if (cb) cb();
      }
    });
  }

  loadLivenessAudits(): void {
    this.adminRepo.getLivenessAudits().subscribe({
      next: audits => this.livenessAudits.set(audits),
      error: () => this.livenessAudits.set([])
    });
  }

  flagImpersonation(auditId: string, cb?: () => void): void {
    this.adminRepo.flagImpersonation(auditId).subscribe({
      next: () => {
        this.livenessAudits.update(list =>
          list.map(a => a.id === auditId ? { ...a, status: 'flagged_impersonation', liveness_passed: false } : a)
        );
        if (cb) cb();
      }
    });
  }

  loadWatermarkPolicy(): void {
    this.adminRepo.getWatermarkPolicy().subscribe({
      next: policy => this.watermarkPolicy.set(policy),
      error: () => this.watermarkPolicy.set(null)
    });
  }

  updateWatermarkPolicy(policy: Partial<WatermarkPolicyConfig>, cb?: () => void): void {
    this.adminRepo.updateWatermarkPolicy(policy).subscribe({
      next: () => {
        this.loadWatermarkPolicy();
        if (cb) cb();
      }
    });
  }

  decodeWatermark(payload?: any, cb?: (res: WatermarkDecodeResult) => void): void {
    this.adminRepo.decodeWatermark(payload).subscribe({
      next: res => {
        this.decodedWatermarkResult.set(res);
        if (cb) cb(res);
      }
    });
  }

  loadMultiTrackReplay(sessionId: string): void {
    this.adminRepo.getMultiTrackReplay(sessionId).subscribe({
      next: replay => this.multiTrackReplay.set(replay),
      error: () => this.multiTrackReplay.set(null)
    });
  }

  loadCodecPolicies(): void {
    this.adminRepo.getCodecPolicies().subscribe({
      next: policies => this.codecPolicies.set(policies),
      error: () => this.codecPolicies.set([])
    });
  }

  updateCodecPolicy(policy: Partial<CodecPolicyProfile>, cb?: () => void): void {
    this.adminRepo.updateCodecPolicy(policy).subscribe({
      next: () => {
        this.loadCodecPolicies();
        if (cb) cb();
      }
    });
  }

  loadTelephonyGateway(): void {
    this.adminRepo.getTelephonyGatewayStatus().subscribe({
      next: report => this.telephonyGateway.set(report),
      error: () => this.telephonyGateway.set(null)
    });
  }

  dropTelephonyBridgeParticipant(legId: string, cb?: () => void): void {
    this.adminRepo.dropTelephonyBridgeParticipant(legId).subscribe({
      next: () => {
        this.loadTelephonyGateway();
        if (cb) cb();
      }
    });
  }

  loadTranslationSwitchboard(): void {
    this.adminRepo.getTranslationSwitchboard().subscribe({
      next: data => this.translationSwitchboard.set(data),
      error: () => this.translationSwitchboard.set(null)
    });
  }

  dispatchTranslationBridge(sessionId: string, sourceLang: string, targetLang: string, voiceDubbing: boolean, cb?: () => void): void {
    this.adminRepo.dispatchTranslationBridge(sessionId, sourceLang, targetLang, voiceDubbing).subscribe({
      next: () => {
        this.loadTranslationSwitchboard();
        if (cb) cb();
      }
    });
  }

  loadCancellationUnderwriting(): void {
    this.adminRepo.getCancellationUnderwriting().subscribe({
      next: data => this.cancellationUnderwriting.set(data),
      error: () => this.cancellationUnderwriting.set(null)
    });
  }

  adjustMentorRollingReserve(mentorId: string, holdPercent: number, reason: string, cb?: () => void): void {
    this.adminRepo.adjustMentorRollingReserve(mentorId, holdPercent, reason).subscribe({
      next: () => {
        this.loadCancellationUnderwriting();
        if (cb) cb();
      }
    });
  }

  issueApologyVoucher(mentorId: string, menteeEmail: string, sessionId: string, cb?: (res: ApologyVoucherResult) => void): void {
    this.adminRepo.issueApologyVoucher(mentorId, menteeEmail, sessionId).subscribe({
      next: res => {
        this.loadCancellationUnderwriting();
        if (cb) cb(res);
      }
    });
  }

  loadEnterpriseBranding(): void {
    this.adminRepo.getEnterpriseBranding().subscribe({
      next: branding => this.enterpriseBranding.set(branding),
      error: () => this.enterpriseBranding.set([])
    });
  }

  updateEnterpriseBranding(branding: Partial<EnterpriseWhiteLabelBranding>, cb?: () => void): void {
    this.adminRepo.updateEnterpriseBranding(branding).subscribe({
      next: () => {
        this.loadEnterpriseBranding();
        if (cb) cb();
      }
    });
  }

  loadSubscriptionPlans(activeOnly = false): void {
    this.adminRepo.listSubscriptionPlans(activeOnly).subscribe({
      next: plans => this.subscriptionPlans.set(plans),
      error: () => this.subscriptionPlans.set([])
    });
  }

  createSubscriptionPlan(req: CreateSubscriptionPlanRequest, cb?: (plan: SubscriptionPlan) => void, errCb?: (err: any) => void): void {
    this.isCreatingPlan.set(true);
    this.adminRepo.createSubscriptionPlan(req).subscribe({
      next: plan => {
        this.isCreatingPlan.set(false);
        this.loadSubscriptionPlans();
        if (cb) cb(plan);
      },
      error: err => {
        this.isCreatingPlan.set(false);
        if (errCb) errCb(err);
      }
    });
  }

  toggleSubscriptionPlanStatus(id: string, isActive: boolean, cb?: (plan: SubscriptionPlan) => void): void {
    this.adminRepo.toggleSubscriptionPlanStatus(id, isActive).subscribe({
      next: plan => {
        this.loadSubscriptionPlans();
        if (cb) cb(plan);
      }
    });
  }
}


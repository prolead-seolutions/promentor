import { Observable } from 'rxjs';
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
  MentorApplication,
  OutboxEvent,
  SystemBackup,
  AdminRole,
  LiveSessionRoom,
  CallQualityPlatformMetrics,
  SupplyDemandImbalance,
  MentorQualityMetrics,
  WebhookAuditLogEntry,
  TaxReportSummary,
  RAGDocument,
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
} from '../models';

export * from './index';

export abstract class AdminRepository {
  // Statistics & Metrics
  abstract getStats(): Observable<AdminStats>;
  abstract getFinancialOverview(): Observable<PlatformFinancialOverview>;
  abstract getSystemHealth(): Observable<SystemHealthReport>;

  // User Management
  abstract listUsers(role?: string, page?: number, query?: string): Observable<{ users: AdminUserSummary[]; total: number }>;
  abstract getUserDetail(userId: string): Observable<AdminUserDetail>;
  abstract verifyUserEmail(userId: string): Observable<{ emailVerifiedAt: string }>;
  abstract toggleUserStatus(userId: string, isActive: boolean): Observable<{ success: boolean }>;
  abstract verifyMentor(mentorId: string, isApproved: boolean): Observable<{ success: boolean }>;
  abstract impersonateUser(userId: string): Observable<{ token: string }>;
  abstract shadowbanUser(userId: string, isShadowbanned: boolean): Observable<{ success: boolean }>;
  abstract revokeSessions(userId: string): Observable<{ success: boolean }>;
  abstract forcePasswordReset(userId: string): Observable<{ success: boolean }>;
  abstract gdprEraseUser(userId: string): Observable<{ success: boolean }>;
  abstract updateMentorCommission(mentorId: string, commissionPercent: number): Observable<{ success: boolean }>;
  abstract issueStrike(userId: string, reason: string, severity?: string): Observable<{ success: boolean }>;
  abstract assignUserRole(userId: string, role: string): Observable<{ success: boolean }>;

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
  abstract getDisputes(status?: string): Observable<any[]>;
  abstract getIdentityVerifications(status?: string): Observable<any[]>;
  abstract reviewIdentityVerification(id: string, status: 'approved' | 'rejected', note?: string): Observable<{ message: string }>;
  abstract getContentModerationQueue(): Observable<ContentModerationItem[]>;
  abstract moderateContent(contentId: string, action: 'approve' | 'remove'): Observable<{ success: boolean }>;

  // Pricing Rules & Campaigns
  abstract getPricingRules(): Observable<PricingRule[]>;
  abstract createPricingRule(rule: Partial<PricingRule>): Observable<PricingRule>;
  abstract deletePricingRule(id: string): Observable<{ success: boolean }>;
  abstract getCampaigns(): Observable<MarketingCampaign[]>;
  abstract createCampaign(campaign: Partial<MarketingCampaign>): Observable<MarketingCampaign>;
  abstract getCoupons(): Observable<any[]>;
  abstract createCoupon(coupon: any): Observable<any>;
  abstract updateCoupon(id: string, payload: any): Observable<any>;

  // Broadcast & Maintenance
  abstract broadcastAnnouncement(title: string, message: string, targetRole?: string): Observable<{ success: boolean }>;
  abstract toggleMaintenanceMode(enabled: boolean): Observable<{ success: boolean }>;

  // Mentor Applications Queue & Approval
  abstract getMentorApplications(status?: string): Observable<MentorApplication[]>;
  abstract reviewMentorApplication(id: string, action: 'approved' | 'rejected' | 'pending', reviewNote?: string): Observable<{ message: string }>;

  // System Operations & Outbox
  abstract getOutboxEvents(): Observable<OutboxEvent[]>;
  abstract retryOutboxEvent(id: string): Observable<{ success: boolean }>;
  abstract purgeDeadLetter(): Observable<{ success: boolean }>;
  abstract getSystemBackups(): Observable<SystemBackup[]>;
  abstract triggerSystemBackup(): Observable<{ success: boolean; filename: string }>;
  abstract purgeCache(key?: string): Observable<{ success: boolean }>;

  // Sessions Ops
  abstract getLiveRooms(): Observable<LiveSessionRoom[]>;
  abstract getLiquidityMetrics(): Observable<SupplyDemandImbalance[]>;
  abstract rescueSession(roomId: string, targetMentorId?: string): Observable<{ success: boolean; message: string }>;
  abstract getCallQualityMetrics(): Observable<CallQualityPlatformMetrics>;
  abstract getWebhookAuditLogs(source?: string): Observable<{ events: WebhookAuditLogEntry[]; total: number }>;
  abstract getMentorQualityMetrics(mentorId: string): Observable<MentorQualityMetrics>;
  abstract getTaxReport(year: number): Observable<TaxReportSummary>;
  abstract moderateLiveSession(roomId: string, action: string, peerId?: string, announcement?: string): Observable<{ success: boolean; message: string }>;
  abstract listRAGDocuments(): Observable<RAGDocument[]>;
  abstract ingestRAGDocument(title: string, content: string): Observable<{ success: boolean; message: string; document: RAGDocument }>;

  // AI Governance
  abstract getPrompts(): Observable<AIPromptConfig[]>;
  abstract updatePrompt(id: string, systemPrompt: string, temperature: number): Observable<{ success: boolean; message: string }>;
  abstract getAIUsage(): Observable<AITokenUsage[]>;
  abstract runSimilarityTest(query: string): Observable<Array<{ mentor: string; cosine_distance: number; match_confidence: string; tags: string[] }>>;

  // Enterprise
  abstract getOrganizations(): Observable<EnterpriseOrg[]>;

  // Curriculum
  abstract getMasterclasses(): Observable<AdminMasterclass[]>;
  abstract getDiscussions(): Observable<Array<{ id: string; title: string; author: string; repliesCount: number; isPinned: boolean; isLocked: boolean }>>;
  abstract getRoadmaps(): Observable<RoadmapTemplate[]>;

  // Webhooks
  abstract getWebhooks(): Observable<WebhookSubscription[]>;

  // Roles & RBAC
  abstract listRoles(): Observable<AdminRole[]>;
  abstract createRole(role: Partial<AdminRole>): Observable<AdminRole>;
  abstract deleteRole(roleId: string): Observable<{ success: boolean }>;
  abstract listPermissions(): Observable<string[]>;

  // Data Export
  abstract exportDataset(dataset: string, format?: string): Observable<Blob>;

  // WebRTC Telemetry, Recordings, AI Meeting Intelligence & Mentor Reliability
  abstract getSessionTelemetry(sessionId: string): Observable<SessionTelemetryDetails>;
  abstract getSessionRecordings(): Observable<SessionRecordingItem[]>;
  abstract getMeetingIntelligence(sessionId: string): Observable<MeetingIntelligence>;
  abstract getMentorReliability(): Observable<MentorReliabilityScorecard[]>;
  abstract replayDeadLetterWebhook(eventId: string, targetUrl: string): Observable<{ status: string; message: string }>;

  // Advanced Operations: Funnel, Breakouts, Whiteboard, DM Shield, Waitlist Demand & SFU Gateway
  abstract getConversionFunnel(): Observable<ConversionFunnelReport>;
  abstract createMasterclassBreakouts(masterclassId: string, count: number, durationMinutes: number): Observable<MasterclassBreakoutSession>;
  abstract getSessionWhiteboardArtifacts(sessionId: string): Observable<SessionWhiteboardArtifacts>;
  abstract getFlaggedDirectMessages(): Observable<FlaggedDirectMessage[]>;
  abstract resolveFlaggedDirectMessage(id: string, action: string): Observable<{ status: string; message: string }>;
  abstract getMarketplaceWaitlistDemand(): Observable<WaitlistDemandReport>;
  abstract getSFUGatewayMetrics(): Observable<SFUGatewayMetrics>;

  // Enterprise Cohorts & Invoices
  abstract getEnterpriseCohorts(): Observable<EnterpriseCohort[]>;
  abstract createEnterpriseCohort(payload: { name: string; sponsor_name: string; scholars_count: number; monthly_stipend_cents: number }): Observable<EnterpriseCohort>;
  abstract getCorporateInvoices(): Observable<CorporateInvoice[]>;

  // AI Coach Benchmark
  abstract runAICoachBenchmark(scenario: string, promptId?: string): Observable<AICoachBenchmarkResult>;

  // Instant Matching Radar & Dispatch
  abstract getInstantMatchRadar(): Observable<InstantMatchRadar>;
  abstract dispatchInstantMatch(menteeId: string, mentorId: string): Observable<{ status: string; room_id: string; room_url: string; message: string; dispatched_at: string }>;

  // Tiered Commissions & Dynamic Surge
  abstract getCommissionTiers(): Observable<CommissionTiersOverview>;
  abstract updateCommissionTiers(tiers: CommissionTier[], surgeSchedules: SurgeSchedule[]): Observable<{ status: string; message: string }>;

  // Curriculum Skill Tree
  abstract getRoadmapSkillTree(roadmapId: string): Observable<RoadmapSkillTree>;

  // WebRTC Chaos Simulation
  abstract simulateNetworkChaos(packetLossPct: number, jitterMs: number, bandwidthKbps: number): Observable<ChaosSimulationResult>;

  // SCIM 2.0 Directory Sync & Deprovisioning
  abstract getSCIMSyncLogs(): Observable<SCIMSyncLog[]>;
  abstract deprovisionSCIMUser(userEmail: string, orgId?: string): Observable<{ status: string; message: string }>;
  abstract getSCIMDirectoryDrift(): Observable<SCIMDirectoryDriftItem[]>;

  // Stripe Chargebacks & Certified Dispute Packager
  abstract getChargebackDisputes(): Observable<ChargebackDispute[]>;
  abstract packageDisputeEvidence(disputeId: string): Observable<ChargebackEvidencePackage>;
  abstract submitStripeDispute(disputeId: string): Observable<{ status: string; message: string }>;

  // Marketplace Search Ranking & Algorithmic Demotion
  abstract getMarketplaceRankingWeights(): Observable<RankingWeightConfig>;
  abstract updateMarketplaceRankingWeights(weights: Partial<RankingWeightConfig>): Observable<{ status: string; message: string }>;
  abstract simulateMarketplaceRanking(query: string): Observable<MentorRankingSimulationResult[]>;
  abstract setMentorProbation(mentorId: string, probation: boolean, reason: string): Observable<{ status: string; message: string }>;

  // WebRTC Bandwidth Attribution & Egress Quotas
  abstract getBandwidthAttribution(): Observable<BandwidthAttributionReport>;
  abstract setBandwidthQuotas(quotas: any): Observable<{ status: string; message: string }>;

  // Real-Time PII / Secret Compliance Shield
  abstract getPIIAlerts(): Observable<PIISecurityAlert[]>;
  abstract redactPIIAlert(alertId: string): Observable<{ alert_id: string; is_redacted: boolean; message: string }>;

  // Multi-Region SFU Mesh Topology & Failover
  abstract getSFUMeshTopology(): Observable<SFUMeshTopology>;
  abstract triggerSFUMeshFailover(degradedNode: string, targetNode: string): Observable<{ status: string; message: string }>;

  // Live Supervisor Shadowing & Whispering Studio
  abstract shadowLiveRoom(roomId: string): Observable<ShadowSessionResult>;
  abstract whisperToMentor(roomId: string, channel: string, message: string): Observable<WhisperDispatchResult>;
  abstract getSupervisorAudits(): Observable<SupervisorSessionAudit[]>;

  // Multimodal Engagement Velocity & Talk-Time Heatmap
  abstract getEngagementVelocity(): Observable<EngagementVelocityReport>;

  // Enterprise SLA Breach & Automatic Credit Refund Engine
  abstract getEnterpriseSLAMetrics(): Observable<EnterpriseSLAMetrics>;
  abstract claimEnterpriseSLARefund(breachId: string, orgId?: string): Observable<SLARefundClaimResult>;

  // Smart Video Clip Extraction & Social Proof Studio
  abstract getCuratedClips(): Observable<CuratedVideoClip[]>;
  abstract extractVideoClip(sessionId: string, startTime: string, endTime: string, title: string): Observable<CuratedVideoClip>;
  abstract publishCuratedClip(clipId: string): Observable<{ clip_id: string; is_published: boolean; message: string }>;

  // Biometric Identity & Deepfake Liveness Proctor
  abstract getLivenessAudits(): Observable<BiometricLivenessAudit[]>;
  abstract flagImpersonation(auditId: string): Observable<{ audit_id: string; status: string; message: string }>;

  // Dynamic Forensic Video Watermarking & Anti-Leak Vault
  abstract getWatermarkPolicy(): Observable<WatermarkPolicyConfig>;
  abstract updateWatermarkPolicy(policy: Partial<WatermarkPolicyConfig>): Observable<{ status: string; message: string }>;
  abstract decodeWatermark(payload?: any): Observable<WatermarkDecodeResult>;

  // Multi-Track Session Replay & Interactive Forensic Timeline
  abstract getMultiTrackReplay(sessionId: string): Observable<MultiTrackSessionReplay>;

  // Codec & Simulcast Policy Governor
  abstract getCodecPolicies(): Observable<CodecPolicyProfile[]>;
  abstract updateCodecPolicy(policy: Partial<CodecPolicyProfile>): Observable<{ status: string; message: string }>;

  // Enterprise SIP / PSTN Telephony Gateway
  abstract getTelephonyGatewayStatus(): Observable<TelephonyGatewayReport>;
  abstract dropTelephonyBridgeParticipant(legId: string): Observable<{ status: string; message: string }>;

  // Live Multilingual Translation Switchboard
  abstract getTranslationSwitchboard(): Observable<TranslationSwitchboardReport>;
  abstract dispatchTranslationBridge(sessionId: string, sourceLang: string, targetLang: string, voiceDubbing: boolean): Observable<{ status: string; message: string }>;

  // Mentor Cancellation Liability & Automated Rolling Reserve Engine
  abstract getCancellationUnderwriting(): Observable<CancellationUnderwritingReport>;
  abstract adjustMentorRollingReserve(mentorId: string, holdPercent: number, reason: string): Observable<{ status: string; message: string }>;
  abstract issueApologyVoucher(mentorId: string, menteeEmail: string, sessionId: string): Observable<ApologyVoucherResult>;

  // Enterprise White-Label Branding & Room Canvas Studio
  abstract getEnterpriseBranding(): Observable<EnterpriseWhiteLabelBranding[]>;
  abstract updateEnterpriseBranding(branding: Partial<EnterpriseWhiteLabelBranding>): Observable<{ status: string; message: string }>;

  // CMS & Dynamic Page Content
  abstract getPageSections(pageKey: string): Observable<import('../models/marketing.model').PageSection[]>;
  abstract updatePageSection(pageKey: string, sectionKey: string, payload: Partial<import('../models/marketing.model').PageSection>): Observable<import('../models/marketing.model').PageSection>;
  abstract resetPageSections(pageKey: string): Observable<{ message: string }>;

  // Subscription Plans & Stripe Sync
  abstract listSubscriptionPlans(activeOnly?: boolean): Observable<SubscriptionPlan[]>;
  abstract createSubscriptionPlan(req: CreateSubscriptionPlanRequest): Observable<SubscriptionPlan>;
  abstract toggleSubscriptionPlanStatus(id: string, isActive: boolean): Observable<SubscriptionPlan>;
}

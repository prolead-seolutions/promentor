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

export interface FeatureFlag {
  key: string;
  description: string;
  enabled: boolean;
  rolloutPercentage: number;
}

export interface AuditLogEntry {
  id: string;
  action: string;
  actorId?: string;
  actorEmail: string;
  targetResource: string;
  targetType?: string;
  targetId?: string;
  ipAddress: string;
  createdAt: string;
  timestamp?: string;
  details?: Record<string, any>;
}

export interface WebhookAuditLogEntry {
  id: string;
  event_id: string;
  source: 'prolead_meet' | 'stripe' | string;
  created_at: string;
  payload?: any;
}

export interface OutboxEvent {
  id: string;
  topic?: string;
  eventType?: string;
  aggregateType?: string;
  aggregateId?: string;
  payloadJson?: string;
  status: 'pending' | 'published' | 'processed' | 'failed' | 'dead_letter';
  retryCount: number;
  lastError?: string;
  createdAt: string;
}

export interface SystemBackup {
  id: string;
  filename: string;
  sizeBytes: number;
  status: 'completed' | 'in_progress' | 'failed';
  createdAt: string;
}

export interface BroadcastAnnouncement {
  id?: string;
  title: string;
  message: string;
  targetRole?: string;
  createdAt?: string;
}

export interface WebhookSubscription {
  id: string;
  endpointUrl: string;
  events: string[];
  status: 'active' | 'failing' | 'paused';
  lastDeliveryAt: string;
  successRatePercent: number;
}

export interface SFUNodeHealth {
  region: string;
  status: 'healthy' | 'degraded';
  latency_ms: number;
  active_rooms: number;
  cpu_usage_pct: number;
}

export interface SFUGatewayMetrics {
  p2p_direct_pct: number;
  turn_relay_pct: number;
  active_sfu_tracks: number;
  ice_negotiation_ms: number;
  global_nodes: SFUNodeHealth[];
  last_updated: string;
}

export interface FunnelStage {
  stage: string;
  count: number;
  conversion_rate: number;
  dropoff_rate: number;
}

export interface CohortRetention {
  cohort: string;
  initial_mentees: number;
  week_1: number;
  week_2: number;
  week_4: number;
  week_8: number;
  week_12: number;
}

export interface ConversionFunnelReport {
  stages: FunnelStage[];
  cohort_retention: CohortRetention[];
  overall_conversion_pct: number;
  avg_time_to_book_hours: number;
  highest_friction_stage: string;
}

export interface ChaosSimulationResult {
  chaos_simulation_status: string;
  injected_packet_loss_pct: number;
  injected_jitter_ms: number;
  throttled_bandwidth_kbps: number;
  audio_priority_fallback: boolean;
  resolution_downgrade: string;
  client_connection_state: string;
  call_dropped: boolean;
  recovery_time_ms: number;
  message: string;
}

export interface BandwidthAttributionOrg {
  org_name: string;
  total_gb: number;
  p2p_gb: number;
  turn_relay_gb: number;
  estimated_cost_usd: number;
  quota_gb: number;
  utilization_pct: number;
}

export interface BandwidthAttributionReport {
  total_platform_egress_gb: number;
  total_cost_usd: number;
  p2p_direct_pct: number;
  turn_relay_pct: number;
  organizations: BandwidthAttributionOrg[];
}

export interface SFUMeshNode {
  node_id: string;
  region: string;
  lat: number;
  lng: number;
  active_rooms: number;
  active_tracks: number;
  cpu_usage_pct: number;
  status: 'healthy' | 'degraded' | string;
}

export interface SFUMeshPipe {
  from: string;
  to: string;
  rtt_ms: number;
  packet_loss_pct: number;
  status: 'optimal' | 'warning' | 'critical' | string;
}

export interface SFUMeshTopology {
  nodes: SFUMeshNode[];
  pipes: SFUMeshPipe[];
  mesh_state: string;
}

export interface WatermarkPolicyConfig {
  enabled: boolean;
  opacity: number;
  moving_speed: 'slow' | 'medium' | 'fast' | string;
  render_frequency_hz: number;
  include_viewer_id: boolean;
  include_ip_address: boolean;
  include_timestamp: boolean;
  updated_at?: string;
}

export interface WatermarkDecodeResult {
  decoded: boolean;
  leaker_user_id: string;
  leaker_email: string;
  leaker_ip: string;
  session_id: string;
  timestamp: string;
  fingerprint_key: string;
  message: string;
}

export interface SimulcastLayerConfig {
  layer: 'low' | 'medium' | 'high' | 'ultra' | string;
  resolution: string;
  max_bitrate_kbps: number;
  fps: number;
}

export interface CodecPolicyProfile {
  id: string;
  name: string;
  target_tier: string;
  preferred_video_codec: 'AV1' | 'VP9' | 'H.264' | string;
  fallback_video_codec: 'VP9' | 'H.264' | string;
  audio_codec: 'Opus' | string;
  audio_bitrate_kbps: number;
  fec_enabled: boolean;
  nack_buffer_ms: number;
  simulcast_layers: SimulcastLayerConfig[];
  active_rooms_count: number;
  status: 'active' | 'draft' | string;
}

export interface PSTNDialInNumber {
  country: string;
  region: string;
  number: string;
  status: 'online' | 'maintenance' | string;
  carrier: string;
}

export interface PSTNActiveCallLeg {
  id: string;
  room_id: string;
  participant_name: string;
  caller_number: string;
  dial_in_number: string;
  duration_seconds: number;
  jitter_ms: number;
  cost_cents: number;
  status: 'connected' | 'ringing' | 'disconnected' | string;
}

export interface TelephonyGatewayReport {
  gateway_status: string;
  active_calls_count: number;
  sip_trunk_provider: string;
  monthly_telephony_usd: number;
  dial_in_numbers: PSTNDialInNumber[];
  active_legs: PSTNActiveCallLeg[];
}

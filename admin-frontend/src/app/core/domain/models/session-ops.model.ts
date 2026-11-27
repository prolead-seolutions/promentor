export interface LiveSessionRoom {
  id: string;
  mentorName: string;
  menteeName: string;
  topic: string;
  startedAt: string;
  durationMinutes?: number;
  packetLossPercent: number;
  latencyMs: number;
  quality?: 'excellent' | 'good' | 'poor';
  status: 'active' | 'reconnecting' | 'flagged' | 'ended';
  recordingUrl?: string;
}

export interface CallQualityPlatformMetrics {
  total_calls_tracked: number;
  avg_round_trip_time_ms: number;
  avg_packet_loss_pct: number;
  avg_jitter_ms?: number;
  mos_score?: number;
  quality_distribution: {
    excellent: number;
    good: number;
    poor: number;
  };
  reconnection_rate_pct: number;
  total_minutes_streamed: number;
  active_degraded_sessions?: number;
}

export interface SupplyDemandImbalance {
  category: string;
  weeklySearches: number;
  activeMentors: number;
  ratio: number;
  status: 'healthy' | 'underserved' | 'critical';
}

export interface SessionParticipantMetric {
  peer_id: string;
  display_name: string;
  role: string;
  joined_at: string;
  left_at?: string;
  duration_seconds: number;
  duration_formatted: string;
  is_online: boolean;
}

export interface SessionTelemetryDetails {
  session_id: string;
  room_code: string;
  status: string;
  topic: string;
  mos_score: number;
  quality_rating: string;
  duration_seconds: number;
  duration_formatted: string;
  packet_loss_pct: number;
  rtt_ms: number;
  jitter_ms: number;
  bitrate_kbps: number;
  participants: SessionParticipantMetric[];
}

export interface SessionRecordingItem {
  id: string;
  session_id: string;
  topic: string;
  mentor_email: string;
  mentee_email: string;
  recording_url: string;
  storage_provider: string;
  size_formatted: string;
  duration_formatted: string;
  retention_policy: string;
  status: 'ready' | 'processing' | 'archived';
  created_at: string;
}

export interface ComplianceFlag {
  category: string;
  severity: 'low' | 'medium' | 'high';
  snippet: string;
  detected_at: string;
}

export interface MeetingIntelligence {
  session_id: string;
  topic: string;
  mentor_email: string;
  mentee_email: string;
  executive_summary: string;
  key_takeaways: string[];
  action_items: string[];
  sentiment_score: number;
  sentiment_label: string;
  compliance_status: 'compliant' | 'flagged_risk';
  compliance_flags: ComplianceFlag[];
  generated_at: string;
}

export interface WhiteboardElement {
  total_elements: number;
  strokes_count: number;
  shapes_count: number;
  has_diagram: boolean;
  last_edited_by: string;
  preview_svg_path: string;
  exported_png_url?: string;
}

export interface InCallPollOption {
  label: string;
  votes: number;
  percentage: number;
}

export interface InCallPoll {
  id: string;
  question: string;
  total_votes: number;
  is_closed: boolean;
  options: InCallPollOption[];
}

export interface SessionWhiteboardArtifacts {
  session_id: string;
  room_code: string;
  whiteboard: WhiteboardElement;
  polls: InCallPoll[];
}

export interface InstantMatchQueueItem {
  id: string;
  mentee_id: string;
  mentee_name: string;
  topic: string;
  urgency: 'high' | 'critical' | 'standard' | string;
  wait_duration_seconds: number;
  preferred_tags: string[];
}

export interface OnlineStandbyMentor {
  id: string;
  name: string;
  specialty: string;
  hourly_rate_cents: number;
  standby_duration_minutes: number;
  status: 'idle' | 'matching' | string;
}

export interface InstantMatchRadar {
  queue: InstantMatchQueueItem[];
  online_standby_mentors: OnlineStandbyMentor[];
  average_dispatch_latency_seconds: number;
  active_queue_count: number;
}

export interface SupervisorSessionAudit {
  id: string;
  room_id: string;
  topic: string;
  mentor_name: string;
  mentee_name: string;
  proctor_name: string;
  duration_seconds: number;
  whispers_count: number;
  proctor_feedback: string;
  session_rating: 'exemplary' | 'good' | 'needs_improvement' | string;
  timestamp: string;
}

export interface WhisperDispatchResult {
  room_id: string;
  status: string;
  channel: string;
  timestamp: string;
  message: string;
}

export interface ShadowSessionResult {
  room_id: string;
  observer_token: string;
  role: string;
  is_silent: boolean;
  audio_whisper: boolean;
  message: string;
}

export interface SessionEngagementRecord {
  session_id: string;
  topic: string;
  mentor_name: string;
  mentee_name: string;
  mentor_talk_pct: number;
  mentee_talk_pct: number;
  talk_balance_status: 'optimal' | 'mentor_monologue' | 'mentee_monologue' | string;
  interruptions_count: number;
  cognitive_load: 'low' | 'moderate' | 'high' | string;
  sentiment_trajectory: number[];
  monologue_flag: boolean;
}

export interface EngagementVelocityReport {
  average_mentor_talk_pct: number;
  average_mentee_talk_pct: number;
  optimal_balance_ratio: string;
  monologue_rate_pct: number;
  sessions: SessionEngagementRecord[];
}

export interface ReplayTimelineEvent {
  timestamp_seconds: number;
  event_type: 'join' | 'whiteboard_stroke' | 'code_execution' | 'poll_created' | 'whisper_received' | 'milestone_completed' | string;
  actor: string;
  description: string;
  data?: Record<string, any>;
}

export interface MultiTrackSessionReplay {
  session_id: string;
  topic: string;
  duration_seconds: number;
  mentor_name: string;
  mentee_name: string;
  mentor_video_url: string;
  mentee_video_url: string;
  whiteboard_svg_url?: string;
  transcript_vtt_url?: string;
  total_events: number;
  timeline_events: ReplayTimelineEvent[];
}

export interface TranslationBridgeSession {
  session_id: string;
  topic: string;
  source_language: string;
  target_language: string;
  engine: string;
  latency_ms: number;
  accuracy_score: number;
  hud_subtitles_on: boolean;
  voice_dubbing_on: boolean;
  status: 'active_translating' | 'paused' | string;
}

export interface TranslationSwitchboardReport {
  active_sessions: TranslationBridgeSession[];
  supported_languages: string[];
  total_translated_min: number;
  average_latency_ms: number;
}

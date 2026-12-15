export type SessionStatus = 'pending' | 'confirmed' | 'scheduled' | 'in_progress' | 'completed' | 'cancelled' | 'rescheduled';

export interface MentorshipSession {
  id: string;
  mentorId: string;
  mentorName: string;
  mentorAvatar: string;
  mentorTitle: string;
  menteeId: string;
  menteeName: string;
  menteeAvatar?: string;
  menteeTitle?: string;
  menteeCompany?: string;
  menteeBio?: string;
  menteeEmail?: string;
  scheduledAt?: string;
  date?: string;
  time?: string;
  timezone?: string;
  durationMinutes: number;
  status: SessionStatus;
  bookingStatus?: 'pending_approval' | 'confirmed' | 'rejected' | string;
  topic: string;
  agenda?: string;
  notes?: string;
  roomUrl?: string;
  meetingLink?: string;
  recordingUrl?: string;
  price?: number;
  priceCents?: number;
  currency?: string;
  rating?: number;
  review?: string;
  bookedAt?: string;
  createdAt?: string;
}

export type BookingRequest = BookSessionRequest;

export interface PaymentIntent {
  id: string;
  clientSecret: string;
  amount: number;
  status: string;
}

export interface BookSessionRequest {
  mentorId: string;
  scheduledAt: string;
  durationMinutes: number;
  topic: string;
  targetMilestone?: string;
  notes?: string;
  usePackageCredit?: boolean;
  /** IANA zone in which scheduledAt's wall-clock time is expressed (the mentor's zone). */
  timezone?: string;
}

export interface BookRecurringRequest {
  mentorId: string;
  startDate: string;
  frequency: 'weekly' | 'biweekly' | 'monthly';
  totalSessions: number;
  topic: string;
}

export interface SessionAgendaItem {
  id: string;
  title: string;
  durationMinutes: number;
  completed: boolean;
  notes?: string;
}

export interface SessionAgenda {
  sessionId: string;
  items: SessionAgendaItem[];
}

export interface SessionWorkspace {
  sessionId: string;
  content: string;
  language: string;
  updatedAt: string;
}

export interface WorkspaceRunRequest {
  code: string;
  language: string;
}

export interface WorkspaceRunResult {
  stdout: string;
  stderr: string;
  exitCode: number;
  executionTimeMs: number;
}

export interface SessionPrework {
  sessionId: string;
  questions: { question: string; answer: string }[];
  submittedAt: string;
}

export interface SessionGoal {
  id: string;
  sessionId: string;
  title: string;
  score?: number;
  maxScore?: number;
  feedback?: string;
}

export interface SessionNote {
  id: string;
  sessionId: string;
  authorId: string;
  content: string;
  createdAt: string;
  isPrivate: boolean;
}

export interface KeyMoment {
  id: string;
  sessionId: string;
  timestampSeconds: number;
  title: string;
  summary: string;
}

export interface QuickFeedback {
  sessionId: string;
  rating: number;
  clarityScore: number;
  actionabilityScore: number;
  comment?: string;
}

export interface MentorAvailabilitySlot {
  dayOfWeek: number; // 0=Sunday, 1=Monday...
  startTime: string; // '09:00'
  endTime: string;   // '17:00'
  timezone: string;
}

export interface CancellationPolicy {
  freeCancellationHours: number;
  lateCancellationFeePercent: number;
  noShowFeePercent: number;
}

export interface AvailabilitySetting {
  timezone: string;
  minNoticeHours: number;
  bookingWindowWeeks: number;
  maxPerDay: number;
  bufferMinutes: number;
  isAcceptingMentees: boolean;
}

export interface AvailabilityOverride {
  id: string;
  mentorId?: string;
  mentor_id?: string;
  date: string;
  isUnavailable?: boolean;
  is_unavailable?: boolean;
  startTime?: string;
  start_time?: string;
  endTime?: string;
  end_time?: string;
  reason?: string;
  createdAt?: string;
  created_at?: string;
}

export interface FullAvailabilityResponse {
  slots: { id?: string; mentor_id?: string; day_of_week: number; start_time: string; end_time: string }[];
  schedule: { day_of_week: number; active: boolean; slots: { start_time: string; end_time: string }[] }[];
  settings: AvailabilitySetting;
  overrides: AvailabilityOverride[];
}

export interface CoMentorSplit {
  sessionId: string;
  leadMentorId: string;
  coMentorId: string;
  coMentorSharePercent: number;
}

export interface CalendarSyncConfig {
  provider: string;
  calendar_id: string;
  sync_enabled: boolean;
  import_busy_blocks: boolean;
  auto_create_events: boolean;
  sync_status: string;
  last_synced_at?: string;
}

export interface CreateGroupSessionPayload {
  session_date: string;
  start_time: string;
  end_time: string;
  timezone?: string;
  capacity: number;
  topic: string;
  notes?: string;
}

export interface GroupSessionItem {
  id: string;
  mentor_id: string;
  session_date: string;
  start_time: string;
  end_time: string;
  timezone?: string;
  status: string;
  capacity: number;
  participant_count?: number;
  topic: string;
  notes?: string;
  mentor_name?: string;
  mentor_avatar?: string;
  mentor_title?: string;
}

export interface SessionParticipantItem {
  id: string;
  session_id: string;
  user_id: string;
  status: string;
  joined_at: string;
}

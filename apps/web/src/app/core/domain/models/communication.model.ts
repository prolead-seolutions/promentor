export interface ChatMessage {
  id: string;
  senderId: string;
  receiverId: string;
  content: string;
  timestamp: string;
  isRead: boolean;
  attachmentUrl?: string;
  attachmentType?: 'image' | 'pdf' | 'audio' | 'code';
  reactions?: { [emoji: string]: string[] }; // emoji -> list of user IDs
}

export interface MessageReactionRequest {
  messageId: string;
  emoji: string;
}

export interface VideoRoomCredentials {
  sessionId?: string;
  session_id?: string;
  roomName?: string;
  room_id?: string;
  roomCode?: string;
  room_code?: string;
  roomUrl?: string;
  room_url?: string;
  token?: string;
  provider?: string;
  serverUrl?: string;
}

export interface VideoCallParticipantMetric {
  peer_id?: string;
  peerId?: string;
  display_name?: string;
  displayName?: string;
  role?: string;
  joined_at?: string;
  joinedAt?: string;
  left_at?: string;
  leftAt?: string;
  duration_seconds?: number;
  durationSeconds?: number;
  duration_formatted?: string;
  durationFormatted?: string;
  is_online?: boolean;
  isOnline?: boolean;
}

export interface VideoCallMetrics {
  session_id?: string;
  sessionId?: string;
  room_code?: string;
  roomCode?: string;
  is_active?: boolean;
  isActive?: boolean;
  duration_seconds?: number;
  durationSeconds?: number;
  duration_minutes?: number;
  durationMinutes?: number;
  duration_formatted?: string;
  durationFormatted?: string;
  started_at?: string;
  startedAt?: string;
  ended_at?: string;
  endedAt?: string;
  active_participant_count?: number;
  activeParticipantCount?: number;
  total_participants_seen?: number;
  totalParticipantsSeen?: number;
  mos_score?: number;
  mosScore?: number;
  quality_rating?: string;
  qualityRating?: string;
  participants?: VideoCallParticipantMetric[];
}

export interface CalendarInviteLinks {
  session_id: string;
  topic: string;
  ics_url: string;
  google_calendar_url: string;
  outlook_web_url: string;
  office365_url: string;
  yahoo_calendar_url: string;
}

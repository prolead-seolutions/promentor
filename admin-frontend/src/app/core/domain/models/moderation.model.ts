export interface FraudAlert {
  id: string;
  userId: string;
  userEmail: string;
  severity: 'low' | 'medium' | 'high' | 'critical';
  reason: string;
  reasons?: string[];
  riskScore?: number;
  triggeredAt: string;
  createdAt?: string;
  dismissed: boolean;
}

export interface ContentModerationItem {
  id: string;
  title?: string;
  type?: string;
  contentType?: string;
  contentId?: string;
  authorName?: string;
  authorEmail?: string;
  authorId?: string;
  flagReason?: string;
  reason?: string;
  snippet?: string;
  contentSnippet?: string;
  severity?: 'low' | 'medium' | 'high' | 'critical';
  reportedCount?: number;
  status: 'pending' | 'approved' | 'removed' | 'resolved';
  createdAt?: string;
}

export interface FlaggedDirectMessage {
  id: string;
  conversation_id: string;
  sender_id: string;
  sender_email: string;
  recipient_id: string;
  recipient_email: string;
  risk_category: string;
  severity: 'low' | 'medium' | 'high';
  original_text: string;
  masked_text: string;
  detected_at: string;
  status: 'pending_review' | 'resolved';
}

export interface PIISecurityAlert {
  id: string;
  session_id: string;
  mentor_name: string;
  mentee_name: string;
  secret_type: string;
  masked_snippet: string;
  severity: 'low' | 'medium' | 'high' | 'critical' | string;
  detected_in: string;
  is_redacted: boolean;
  recording_purged: boolean;
  detected_at: string;
}

export interface BiometricLivenessAudit {
  id: string;
  session_id: string;
  mentor_id: string;
  mentor_name: string;
  id_match_confidence: number;
  spoof_score: number;
  liveness_passed: boolean;
  deepfake_risk: 'none' | 'low' | 'medium' | 'high_facial_geometry_mismatch' | string;
  status: 'verified' | 'flagged_impersonation' | 'pending_review' | string;
  audited_at: string;
}


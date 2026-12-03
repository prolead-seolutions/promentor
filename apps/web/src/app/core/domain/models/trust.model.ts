export interface IDVerificationStatus {
  userId: string;
  status: 'not_submitted' | 'pending' | 'verified' | 'rejected';
  submittedAt?: string;
  verifiedAt?: string;
  rejectionReason?: string;
}

export interface Dispute {
  id: string;
  sessionId: string;
  initiatedByUserId: string;
  reason: string;
  desiredResolution: 'refund' | 'reschedule' | 'compensation';
  status: 'open' | 'under_review' | 'resolved' | 'closed';
  resolutionSummary?: string;
  createdAt: string;
}

export interface IncidentReport {
  id: string;
  reportedUserId: string;
  reportingUserId: string;
  category: 'harassment' | 'no_show' | 'unprofessional' | 'payment_issue' | 'other';
  description: string;
  status: 'pending' | 'reviewed' | 'action_taken';
  createdAt: string;
}

export interface RecordingConsent {
  sessionId: string;
  userId: string;
  consented: boolean;
  timestamp: string;
}

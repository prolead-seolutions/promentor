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


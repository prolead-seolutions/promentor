export interface AsyncReviewRequest {
  mentorId: string;
  title: string;
  deliverableUrl: string; // GitHub PR, Figma link, loom, etc.
  description: string;
  targetResponseHours: number;
}

export interface AsyncReview {
  id: string;
  menteeId: string;
  mentorId: string;
  mentorName: string;
  mentorAvatar?: string;
  title: string;
  deliverableUrl: string;
  description: string;
  status: 'pending' | 'in_review' | 'delivered' | 'rated';
  deliveredVideoUrl?: string;
  writtenFeedback?: string;
  rating?: number;
  requestedAt: string;
  deliveredAt?: string;
}

export interface SessionReview {
  id: string;
  sessionId: string;
  mentorId: string;
  menteeId: string;
  menteeName: string;
  menteeAvatar: string;
  rating: number; // 1 to 5
  feedback: string;
  publicReview: boolean;
  reply?: string;
  repliedAt?: string;
  createdAt: string;
}

export interface SubmitReviewRequest {
  sessionId: string;
  rating: number;
  feedback: string;
  publicReview?: boolean;
}

export interface ReviewReplyRequest {
  reply: string;
}

export type ContentType = 'article' | 'discussion' | 'webinar' | 'workshop' | 'masterclass';

export interface ContentItem {
  id: string;
  authorId: string;
  authorName: string;
  authorAvatar: string;
  title: string;
  slug: string;
  summary: string;
  body: string;
  type: ContentType;
  tags: string[];
  coverImageUrl?: string;
  likesCount: number;
  commentsCount: number;
  isBookmarked?: boolean;
  isLiked?: boolean;
  publishedAt: string;
  durationMinutes?: number;
}

export interface ContentSeries {
  id: string;
  title: string;
  description: string;
  slug?: string;
  authorId: string;
  authorName: string;
  itemsCount: number;
  items: ContentItem[];
}

export interface Question {
  id: string;
  authorId: string;
  authorName: string;
  authorAvatar: string;
  title: string;
  body: string;
  tags: string[];
  answersCount: number;
  acceptedAnswerId?: string;
  createdAt: string;
}

export interface Answer {
  id: string;
  questionId: string;
  authorId: string;
  authorName: string;
  authorAvatar: string;
  body: string;
  upvotesCount: number;
  isAccepted: boolean;
  createdAt: string;
}

export interface ContentComment {
  id: string;
  contentId: string;
  authorId: string;
  authorName: string;
  authorAvatar: string;
  body: string;
  createdAt: string;
}

export interface AssessmentQuestion {
  id: string;
  questionText: string;
  options: string[];
  correctOptionIndex?: number;
}

export interface BenchmarkAssessment {
  id: string;
  title: string;
  domain: string;
  description: string;
  durationMinutes: number;
  totalQuestions: number;
  questions?: AssessmentQuestion[];
}

export interface AssessmentAttempt {
  id: string;
  assessmentId: string;
  assessmentTitle: string;
  scorePercent: number;
  completedAt: string;
  percentileRank: number;
}

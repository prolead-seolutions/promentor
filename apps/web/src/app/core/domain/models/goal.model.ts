export interface CareerGoal {
  id: string;
  title: string;
  targetRole: string;
  timeframe: string;
  progressPercent: number;
  milestones: Milestone[];
}

export interface Milestone {
  id: string;
  title: string;
  completed: boolean;
  dueDate?: string;
  notes?: string;
}

export interface Review {
  id: string;
  sessionId: string;
  authorName: string;
  authorAvatar?: string;
  mentorName: string;
  rating: number;
  text: string;
  tags: string[];
  date: string;
}

export interface AppNotification {
  id: string;
  type: 'session' | 'message' | 'system' | 'match' | 'payment';
  title: string;
  message: string;
  timeAgo: string;
  read: boolean;
  linkUrl?: string;
}

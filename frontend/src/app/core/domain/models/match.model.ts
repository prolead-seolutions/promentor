import { Mentor } from './mentor.model';

export interface MentorSearchQuery {
  q?: string;
  industry?: string;
  minRate?: number;
  maxRate?: number;
  rating?: number;
  verifiedOnly?: boolean;
  skills?: string[];
  page?: number;
  limit?: number;
  sortBy?: 'recommended' | 'rating' | 'rate_low' | 'rate_high' | 'experience';
}

export interface MentorSearchResult {
  mentors: Mentor[];
  total: number;
  page: number;
  totalPages: number;
}

export interface MentorBadge {
  id: string;
  name: string;
  icon: string;
  description: string;
  awardedAt?: string;
}

export interface MentorCalendarSlot {
  date: string;
  startTime: string;
  endTime: string;
  available: boolean;
}

export interface MentorRelationship {
  mentorId: string;
  menteeId: string;
  status: 'active' | 'completed' | 'paused';
  totalSessionsCompleted: number;
  firstSessionDate: string;
  goalsAchievedCount: number;
}

export interface GuidedSearchRequest {
  targetRole: string;
  careerMilestone: string;
  topChallenge: string;
  preferredCadence: string;
  weeklyBudgetMax: number;
}

export interface SkillNode {
  id: string;
  title: string;
  level: number;
  status: 'locked' | 'available' | 'in_progress' | 'completed';
  prerequisiteNodeIds: string[];
}

export interface SkillTree {
  id: string;
  domain: string;
  title: string;
  description: string;
  nodes: SkillNode[];
}

export interface StudyCircle {
  id: string;
  title: string;
  topic: string;
  description: string;
  memberCount: number;
  maxMembers: number;
  nextMeetingTime: string;
  hostMentorName: string;
  isMember?: boolean;
}

export interface AdminMasterclass {
  id: string;
  title: string;
  mentorName: string;
  scheduledAt: string;
  ticketPriceCents: number;
  ticketsSold: number;
  ticketLimit: number;
  status: 'upcoming' | 'live' | 'completed' | 'cancelled' | 'featured';
}

export interface RoadmapTemplate {
  id: string;
  title: string;
  roleTarget?: string;
  category?: string;
  milestoneCount?: number;
  stepsCount?: number;
  durationWeeks?: number;
  enrolledCount?: number;
  status: 'published' | 'draft';
}

export interface BreakoutPod {
  pod_index: number;
  pod_name: string;
  room_code: string;
  target_attendees: number;
  status: string;
}

export interface MasterclassBreakoutSession {
  masterclass_id: string;
  breakout_count: number;
  duration_minutes: number;
  pods: BreakoutPod[];
  created_at: string;
  message: string;
}

export interface SkillTreeNode {
  step_index: number;
  milestone: string;
  competencies: string[];
  linked_course: string;
  duration_weeks: number;
  status: 'core' | 'advanced' | 'specialized' | string;
}

export interface RoadmapSkillTree {
  roadmap_id: string;
  nodes: SkillTreeNode[];
}

export interface CuratedVideoClip {
  id: string;
  title: string;
  mentor_name: string;
  duration_seconds: number;
  insight_moment: string;
  mentee_anonymized: boolean;
  captions_generated: boolean;
  is_published: boolean;
  views_count: number;
  video_url: string;
  thumbnail_url: string;
  created_at: string;
}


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


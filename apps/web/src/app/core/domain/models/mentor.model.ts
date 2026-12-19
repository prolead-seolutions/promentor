export interface Mentor {
  id: string;
  name: string;
  title: string;
  company: string;
  avatarUrl: string;
  bio: string;
  ratePerHour: number;
  rating: number;
  reviewsCount: number;
  matchScore?: number;
  matchReason?: string;
  badge?: string;
  verified: boolean;
  purpleBadgeActive?: boolean;
  industry: string;
  experienceYears: number;
  topics: string[];
  availabilitySlots?: AvailabilitySlot[];
  quote?: string;
  stats?: {
    sessionsCompleted: number;
    menteesGuided: number;
    avgResponseMinutes: number;
  };
}

export interface AvailabilitySlot {
  id: string;
  dayOfWeek: string; // 'Monday', 'Tuesday', etc.
  date?: string; // '2026-10-20'
  time: string; // '10:00 AM'
  available: boolean;
}

export interface MentorFilter {
  query?: string;
  industry?: string;
  minRating?: number;
  maxPrice?: number;
  verifiedOnly?: boolean;
}

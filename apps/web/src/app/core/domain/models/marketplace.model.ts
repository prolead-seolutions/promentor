export interface MentorshipPackage {
  id: string;
  mentor_id: string;
  title: string;
  description: string;
  session_count: number;
  price_cents: number;
  currency: string;
  validity_days: number;
  is_active: boolean;
}

export interface PackageCredit {
  id: string;
  user_id: string;
  mentor_id: string;
  package_id: string;
  credits_total: number;
  credits_used: number;
  expires_at?: string;
}

export interface SpotlightMentor {
  id: string;
  mentorId: string;
  mentorName: string;
  mentorAvatar: string;
  mentorTitle: string;
  tagline: string;
  featuredUntil: string;
}

export interface WaitlistEntry {
  mentorId: string;
  userId: string;
  position: number;
  estimatedWaitDays: number;
  joinedAt: string;
}

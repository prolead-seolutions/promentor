export interface MentorshipPackage {
  id: string;
  mentorId: string;
  title: string;
  description: string;
  sessionCount: number;
  priceCents: number;
  discountPercent: number;
}

export interface PackageCredit {
  id: string;
  packageId: string;
  mentorId: string;
  totalCredits: number;
  remainingCredits: number;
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

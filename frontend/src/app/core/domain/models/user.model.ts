export type UserRole = 'mentee' | 'mentor' | 'admin' | 'super_admin' | 'enterprise_admin';

export interface User {
  id: string;
  email: string;
  name: string;
  title: string;
  company?: string;
  avatarUrl: string;
  role: UserRole;
  bio?: string;
  location?: string;
  goals?: string[];
  joinedAt: string;
  status?: 'active' | 'suspended' | 'pending';
  verified?: boolean;
  isMentorApproved?: boolean;
  profileComplete?: boolean;
  hasMentorApplication?: boolean;
  applicationStatus?: 'none' | 'pending' | 'approved' | 'rejected';
}

export interface UserProfile extends User {
  firstName?: string;
  lastName?: string;
  phone?: string;
  linkedinUrl?: string;
  githubUrl?: string;
  website?: string;
  hourlyRate?: number;
  yearsOfExperience?: number;
  isAcceptingMentees?: boolean;
  expertise?: string[];
  languages?: string[];
  timezone?: string;
}

export interface UserPreferences {
  theme: 'light' | 'dark' | 'system';
  emailNotifications: boolean;
  pushNotifications: boolean;
  marketingEmails: boolean;
  sessionReminders: boolean;
  timezone: string;
  currency: string;
}

export interface AccountSettings {
  twoFactorEnabled: boolean;
  loginAlerts: boolean;
  profileVisibility: 'public' | 'members_only' | 'private';
  dataSharingConsent: boolean;
}

export interface LearningStreak {
  currentStreakDays: number;
  longestStreakDays: number;
  lastCheckInDate: string;
  checkedInToday: boolean;
  totalCheckIns: number;
}

export interface Achievement {
  id: string;
  title: string;
  description: string;
  badgeIcon: string;
  unlockedAt: string;
  progressPercent: number;
}

export interface OnboardingStep {
  id: string;
  title: string;
  description: string;
  completed: boolean;
  actionUrl?: string;
}

export interface OnboardingChecklist {
  steps: OnboardingStep[];
  progressPercent: number;
  isComplete: boolean;
}

export interface MentorApplication {
  id: string;
  applicantId: string;
  fullName: string;
  workEmail: string;
  headline: string;
  currentCompany: string;
  yearsExperience: number;
  primaryDomain: string;
  subSpecialties: string[];
  linkedinUrl: string;
  whyMentor: string;
  status: 'pending' | 'approved' | 'rejected';
  submittedAt: string;
  reviewedAt?: string;
  reviewNotes?: string;
}

export interface UserActivity {
  id: string;
  action: string;
  entityType: string;
  entityId: string;
  timestamp: string;
  metadata?: Record<string, any>;
}

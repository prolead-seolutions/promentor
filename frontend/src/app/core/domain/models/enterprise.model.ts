export interface Organisation {
  id: string;
  name: string;
  domain: string;
  plan: 'enterprise' | 'growth' | 'pilot';
  memberCount: number;
  totalAllocatedBudgetCents: number;
  remainingBudgetCents: number;
  createdAt: string;
}

export interface OrgMember {
  id: string;
  orgId: string;
  userId: string;
  name: string;
  email: string;
  role: 'admin' | 'manager' | 'employee';
  stipendBudgetCents: number;
  stipendSpentCents: number;
}

export interface EnterpriseSkillMatrix {
  orgId: string;
  skills: {
    skillName: string;
    totalEmployeesWithSkill: number;
    targetLevelAverage: number;
    currentLevelAverage: number;
    recommendedMentorsCount: number;
  }[];
}

export interface LearningPath {
  id: string;
  orgId?: string;
  title: string;
  description: string;
  estimatedWeeks: number;
  milestonesCount: number;
  enrolledMembersCount: number;
}

export interface LearningPathProgress {
  learningPathId: string;
  userId: string;
  completedMilestonesCount: number;
  totalMilestonesCount: number;
  progressPercent: number;
}

export interface SCIMUser {
  id: string;
  userName: string;
  name: { formatted: string; familyName: string; givenName: string };
  emails: { value: string; primary: boolean }[];
  active: boolean;
}

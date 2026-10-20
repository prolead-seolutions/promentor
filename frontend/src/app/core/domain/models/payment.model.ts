export interface Payment {
  id: string;
  userId: string;
  amountCents: number;
  currency: string;
  status: 'pending' | 'succeeded' | 'failed' | 'refunded';
  description: string;
  paymentMethod: string;
  createdAt: string;
  invoiceUrl?: string;
}

export interface CheckoutSessionRequest {
  itemId: string;
  itemType: 'session' | 'package' | 'masterclass' | 'tier' | 'retainer';
  priceCents: number;
  successUrl: string;
  cancelUrl: string;
}

export interface CheckoutSessionResponse {
  sessionId: string;
  checkoutUrl: string;
}

export interface EscrowStatus {
  sessionId: string;
  amountCents: number;
  status: 'held' | 'released' | 'refunded';
  holdExpiresAt: string;
}

export interface MenteeExpenditure {
  totalSpentCents: number;
  thisMonthSpentCents: number;
  activeSessionsCount: number;
  completedSessionsCount: number;
  monthlyBreakdown: { month: string; amountCents: number }[];
}

export interface MentorEarnings {
  availableBalanceCents: number;
  pendingEscrowCents: number;
  lifetimeEarningsCents: number;
  completedSessions?: number;
  currency?: string;
  nextPayoutDate?: string;
  payoutHistory?: { id: string; amountCents: number; status: string; date: string }[];
}

export interface MembershipTier {
  id: string;
  mentorId: string;
  name: string;
  description: string;
  priceMonthlyCents: number;
  perks: string[];
  maxMentees?: number;
  currentSubscribersCount: number;
}

export interface SurgePricingRule {
  id: string;
  mentorId: string;
  daysOfWeek: number[];
  startHour: number;
  endHour: number;
  multiplier: number;
}

export interface PromoCoupon {
  code: string;
  discountPercent?: number;
  discountAmountCents?: number;
  validUntil: string;
  maxRedemptions?: number;
}

export interface GiftVoucher {
  id: string;
  code: string;
  amountCents: number;
  senderName: string;
  recipientEmail: string;
  message?: string;
  redeemed: boolean;
}

export interface ReferralInfo {
  referralCode: string;
  referralUrl: string;
  totalReferrals: number;
  creditsEarnedCents: number;
}

export interface MilestoneContract {
  id: string;
  mentorId: string;
  menteeId: string;
  title: string;
  totalBudgetCents: number;
  status: 'draft' | 'active' | 'completed' | 'cancelled';
  milestones: {
    id: string;
    title: string;
    amountCents: number;
    status: 'pending' | 'submitted' | 'released';
    proofUrl?: string;
  }[];
}

export interface MentorshipRetainer {
  id: string;
  mentorId: string;
  menteeId: string;
  monthlyFeeCents: number;
  status: 'active' | 'paused' | 'cancelled';
  startedAt: string;
  sessionsIncludedPerMonth: number;
}

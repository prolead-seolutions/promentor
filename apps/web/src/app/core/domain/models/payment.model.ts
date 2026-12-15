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
  clientSecret?: string;
  paymentIntentId?: string;
}

export interface StripeConnectStatus {
  connected: boolean;
  account_id?: string;
  charges_enabled: boolean;
  payouts_enabled: boolean;
  details_submitted: boolean;
  onboard_url?: string;
  dashboard_url?: string;
}

export interface SetupIntentResponse {
  client_secret: string;
  publishable_key?: string;
}

export interface PaymentMethodItem {
  id: string;
  brand: string;
  last4: string;
  exp_month: number;
  exp_year: number;
  is_default: boolean;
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

export interface UserSubscription {
  id?: string;
  user_id: string;
  tier: 'free' | 'premium_monthly' | 'premium_annual' | string;
  status: 'active' | 'inactive' | 'canceled' | 'past_due' | string;
  current_period_end?: string;
  stripe_customer_id?: string;
  stripe_subscription_id?: string;
  created_at?: string;
  updated_at?: string;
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
  mentor_id: string;
  name: string;
  price_cents: number;
  interval: 'monthly' | 'quarterly' | 'yearly' | string;
  perks: string;
  is_active: boolean;
}

export interface TierSubscription {
  id: string;
  tier_id: string;
  mentor_id: string;
  subscriber_id: string;
  status: string;
  current_end: string;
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

export interface SubscriptionPlanItem {
  id: string;
  name: string;
  slug: string;
  description: string;
  amount_cents: number;
  currency: string;
  interval: 'month' | 'year' | string;
  interval_count: number;
  features: string[];
  is_active: boolean;
}

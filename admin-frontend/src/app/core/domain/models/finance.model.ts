export interface PlatformFinancialOverview {
  totalEscrowCents: number;
  pendingPayoutsCents: number;
  monthlyVolumeCents: number;
  netRevenueCents: number;
  currency: string;
}

export interface EscrowHold {
  sessionId: string;
  amountCents: number;
  currency: string;
  heldUntil: string;
  status: 'held' | 'released' | 'refunded' | 'disputed';
  mentorName: string;
  menteeName: string;
}

export interface MentorTaxSummaryItem {
  mentor_id: string;
  mentor_name: string;
  mentor_email: string;
  gross_earnings_cents: number;
  net_payout_cents: number;
  platform_fee_cents: number;
  sessions_count: number;
  eligible_1099_nec: boolean;
}

export interface TaxReportSummary {
  tax_year: number;
  total_gross_cents: number;
  total_net_payouts_cents: number;
  total_platform_fees_cents: number;
  mentors_count: number;
  mentors: MentorTaxSummaryItem[];
  generated_at: string;
}

export interface CommissionTier {
  tier_id: string;
  tier_name: string;
  min_monthly_sessions: number;
  max_monthly_sessions: number;
  platform_take_rate: number;
  active_mentors_count: number;
}

export interface SurgeSchedule {
  name: string;
  days?: string;
  hours?: string;
  trigger?: string;
  multiplier: number;
  is_active: boolean;
}

export interface CommissionTiersOverview {
  commission_tiers: CommissionTier[];
  surge_schedules: SurgeSchedule[];
  retained_gmv_projected: number;
}

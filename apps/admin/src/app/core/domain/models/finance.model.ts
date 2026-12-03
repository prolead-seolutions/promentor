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

export interface ChargebackDispute {
  id: string;
  session_id: string;
  mentee_name: string;
  mentee_email: string;
  mentor_name: string;
  disputed_amount_cents: number;
  fee_cents: number;
  reason: string;
  evidence_deadline: string;
  status: 'needs_response' | 'under_review' | 'won' | 'lost' | string;
  session_attended: boolean;
  call_duration_min: number;
  mos_quality: number;
  created_at: string;
}

export interface ChargebackEvidencePackage {
  dispute_id: string;
  certified_pdf_url: string;
  attendance_verified: boolean;
  call_duration_seconds: number;
  telemetry_mos_score: number;
  chat_messages_count: number;
  whiteboard_drawn_count: number;
  generated_at: string;
  message: string;
}

export interface MentorCancellationLiabilityRecord {
  mentor_id: string;
  name: string;
  email: string;
  completed_sessions: number;
  late_cancellations: number;
  liability_score: number;
  risk_tier: 'ultra_reliable' | 'standard' | 'high_cancellation_risk' | string;
  current_reserve_cents: number;
  reserve_hold_percent: number;
  disputed_sessions: number;
  status: 'good_standing' | 'reserve_withheld' | 'probation' | string;
}

export interface CancellationUnderwritingReport {
  total_underwritten_mentors: number;
  total_reserve_held_cents: number;
  default_reserve_percent: number;
  apology_voucher_amount_usd: number;
  mentors: MentorCancellationLiabilityRecord[];
}

export interface ApologyVoucherResult {
  status: string;
  amount_usd: number;
  mentee_email: string;
  debited_cents: number;
  message: string;
}

export interface SubscriptionPlan {
  id: string;
  name: string;
  slug: string;
  description: string;
  amount_cents: number;
  currency: string;
  interval: 'month' | 'year';
  interval_count: number;
  stripe_product_id: string;
  stripe_price_id: string;
  is_active: boolean;
  features: string[];
  created_at?: string;
  updated_at?: string;
}

export interface CreateSubscriptionPlanRequest {
  name: string;
  slug: string;
  description?: string;
  amount_cents: number;
  currency: string;
  interval: 'month' | 'year';
  interval_count?: number;
  features?: string[];
}


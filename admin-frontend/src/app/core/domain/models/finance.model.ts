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

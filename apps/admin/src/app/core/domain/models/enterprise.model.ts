export interface EnterpriseOrg {
  id: string;
  name: string;
  domain: string;
  seatsAllocated: number;
  seatsUsed: number;
  monthlyBudgetCents: number;
  spentCents: number;
  ssoProvider: string;
  status: 'active' | 'trial' | 'suspended';
}

export interface EnterpriseCohort {
  id: string;
  name: string;
  sponsor_name: string;
  sponsor_domain?: string;
  scholars_count: number;
  sessions_completed: number;
  monthly_stipend_cents: number;
  spent_stipend_cents: number;
  burn_rate_percent: number;
  status: 'active' | 'graduated' | 'paused' | string;
  created_at: string;
}

export interface CorporateInvoice {
  id: string;
  org_name: string;
  billing_period: string;
  amount_cents: number;
  status: 'paid' | 'pending' | 'overdue' | string;
  due_date: string;
  invoice_pdf_url: string;
}

export interface SCIMSyncLog {
  id: string;
  idp_provider: string;
  event_type: string;
  target_email: string;
  org_name: string;
  status: 'synced' | 'reclaimed' | 'failed' | string;
  attributes: Record<string, string>;
  timestamp: string;
}

export interface SCIMDirectoryDriftItem {
  user_id: string;
  name: string;
  email: string;
  org_name: string;
  idp_status: string;
  promentor_status: string;
  drift_type: string;
  risk_level: 'low' | 'medium' | 'high' | string;
  unspent_cents: number;
}

export interface SLABreachRecord {
  id: string;
  org_name: string;
  session_id: string;
  breach_type: 'call_quality_degraded' | 'mentor_tardiness' | 'recording_unavailable' | string;
  description: string;
  penalty_cents: number;
  auto_credited: boolean;
  refund_credited_at: string;
  status: 'settled' | 'pending_approval' | string;
}

export interface EnterpriseSLAMetrics {
  overall_sla_compliance_pct: number;
  total_breaches_30d: number;
  total_penalty_cents: number;
  breaches: SLABreachRecord[];
}

export interface SLARefundClaimResult {
  status: string;
  breach_id: string;
  amount_cents: number;
  message: string;
  credited_at: string;
}

export interface EnterpriseWhiteLabelBranding {
  org_id: string;
  org_name: string;
  custom_domain: string;
  primary_color: string;
  accent_color: string;
  logo_url: string;
  canvas_watermark_text: string;
  custom_email_footer: string;
  status: 'active' | 'pending_verification' | string;
}

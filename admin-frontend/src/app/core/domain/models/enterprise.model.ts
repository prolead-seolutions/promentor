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

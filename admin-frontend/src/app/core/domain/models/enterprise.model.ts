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

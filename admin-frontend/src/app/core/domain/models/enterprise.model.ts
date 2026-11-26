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

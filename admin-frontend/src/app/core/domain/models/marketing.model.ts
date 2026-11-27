export interface PricingRule {
  id: string;
  category: string;
  minHourlyRateCents: number;
  maxHourlyRateCents: number;
  surgeMultiplier: number;
}

export interface MarketingCampaign {
  id: string;
  name: string;
  discountCode: string;
  discountPercent: number;
  usageCount: number;
  maxUses: number;
  expiresAt: string;
  isActive: boolean;
  targetAudience?: string;
  budgetUsd?: number;
  impressions?: number;
  conversions?: number;
  status?: string;
}

export interface CouponItem {
  id: string;
  code: string;
  discountPercent: number;
  maxUses: number;
  usedCount: number;
  expiresAt: string;
  isActive: boolean;
}

export interface WaitlistCategoryDemand {
  category: string;
  waiting_mentees_count: number;
  active_mentors: number;
  unmet_demand_ratio: number;
  avg_wait_days: number;
  estimated_lost_gmv: number;
  surge_priority: 'normal' | 'elevated' | 'critical';
}

export interface WaitlistDemandReport {
  categories: WaitlistCategoryDemand[];
  total_waiting_mentees: number;
  prepaid_package_credits: number;
  unrecognized_credit_liability: number;
  surge_recommended: boolean;
}

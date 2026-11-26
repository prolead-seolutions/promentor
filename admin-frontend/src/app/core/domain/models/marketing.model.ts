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

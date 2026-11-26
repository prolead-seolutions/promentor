import { Observable } from 'rxjs';
import { PricingRule, MarketingCampaign } from '../models';

export abstract class MarketingRepository {
  abstract getPricingRules(): Observable<PricingRule[]>;
  abstract createPricingRule(rule: Partial<PricingRule>): Observable<PricingRule>;
  abstract deletePricingRule(id: string): Observable<{ success: boolean }>;
  abstract getCampaigns(): Observable<MarketingCampaign[]>;
  abstract createCampaign(campaign: Partial<MarketingCampaign>): Observable<MarketingCampaign>;
  abstract getCoupons(): Observable<any[]>;
  abstract createCoupon(coupon: any): Observable<any>;
}

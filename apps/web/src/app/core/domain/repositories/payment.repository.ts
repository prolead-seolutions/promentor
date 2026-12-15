import { Observable } from 'rxjs';
import {
  Payment,
  CheckoutSessionRequest,
  CheckoutSessionResponse,
  EscrowStatus,
  MenteeExpenditure,
  MentorEarnings,
  MembershipTier,
  TierSubscription,
  SurgePricingRule,
  PromoCoupon,
  GiftVoucher,
  ReferralInfo,
  MilestoneContract,
  MentorshipRetainer,
  UserSubscription,
  SubscriptionPlanItem
} from '../models/payment.model';

export abstract class PaymentRepository {
  abstract processPayment(paymentData: any): Observable<Payment>;
  abstract createCheckoutSession(request: CheckoutSessionRequest): Observable<CheckoutSessionResponse>;
  abstract getUserPayments(): Observable<Payment[]>;
  abstract getPaymentById(id: string): Observable<Payment>;
  abstract getInvoice(paymentId: string): Observable<any>;
  abstract downloadInvoicePDF(paymentId: string): Observable<Blob>;
  abstract downloadReimbursementPacket(paymentId: string, info?: { employeeId?: string; department?: string; justification?: string }): Observable<Blob>;

  // Escrow Operations
  abstract releaseEscrow(sessionId: string): Observable<EscrowStatus>;
  abstract refundEscrow(sessionId: string): Observable<EscrowStatus>;
  abstract convertCurrency(amount: number, fromCurrency: string, toCurrency: string): Observable<{ convertedAmount: number; rate: number }>;

  // Dashboards & Balances
  abstract getMenteeExpenditure(): Observable<MenteeExpenditure>;
  abstract getMentorEarnings(): Observable<MentorEarnings>;
  abstract requestPayout(amountCents: number): Observable<{ payoutId: string; status: string }>;
  abstract getPayouts(): Observable<any[]>;

  // Creator Membership Tiers & Surge Pricing
  abstract getMentorMembershipTiers(mentorId: string): Observable<MembershipTier[]>;
  abstract createMembershipTier(mentorId: string, tier: { name: string; price_cents: number; interval: string; perks: string }): Observable<MembershipTier>;
  abstract deleteMembershipTier(mentorId: string, tierId: string): Observable<{ success: boolean }>;
  abstract subscribeToTier(tierId: string): Observable<TierSubscription>;
  abstract getMyTierSubscriptions(): Observable<TierSubscription[]>;
  abstract getSubscriptionPlans(activeOnly?: boolean): Observable<SubscriptionPlanItem[]>;
  abstract getUserSubscription(): Observable<UserSubscription>;
  abstract subscribe(tier: string, paymentMethodId?: string): Observable<UserSubscription>;
  abstract cancelSubscription(): Observable<{ success: boolean; message: string }>;
  abstract subscribeNewsletter(email: string): Observable<{ success: boolean; message: string }>;
  abstract getSurgePricingRules(mentorId: string): Observable<SurgePricingRule[]>;
  abstract saveSurgePricingRule(rule: Partial<SurgePricingRule>): Observable<SurgePricingRule>;

  // Promotional Coupons & Vouchers
  abstract createCoupon(coupon: PromoCoupon): Observable<PromoCoupon>;
  abstract validateCoupon(code: string): Observable<{ valid: boolean; discountAmountCents?: number; discountPercent?: number }>;
  abstract giftSession(voucher: Partial<GiftVoucher>): Observable<GiftVoucher>;
  abstract redeemGift(code: string): Observable<{ success: boolean; creditAmountCents: number }>;
  abstract getReferralInfo(): Observable<ReferralInfo>;
  abstract applyReferral(code: string): Observable<{ success: boolean }>;

  // Milestone Escrow Contracts & Retainers
  abstract listContracts(): Observable<MilestoneContract[]>;
  abstract getContract(id: string): Observable<MilestoneContract>;
  abstract createContract(contract: Partial<MilestoneContract>): Observable<MilestoneContract>;
  abstract submitMilestoneProof(milestoneId: string, proofUrl: string): Observable<{ success: boolean }>;
  abstract releaseMilestone(milestoneId: string): Observable<{ success: boolean }>;
  abstract listRetainers(): Observable<MentorshipRetainer[]>;
  abstract subscribeRetainer(retainer: Partial<MentorshipRetainer>): Observable<MentorshipRetainer>;
  abstract cancelRetainer(retainerId: string): Observable<{ success: boolean }>;

  // Stripe Connect & Zero-Card Payment Methods
  abstract getStripeConnectStatus(): Observable<import('../models/payment.model').StripeConnectStatus>;
  abstract startStripeConnectOnboarding(returnUrl?: string, refreshUrl?: string): Observable<import('../models/payment.model').StripeConnectStatus>;
  abstract getStripeDashboardUrl(): Observable<{ url: string }>;
  abstract getStripeSetupIntent(email?: string, name?: string): Observable<import('../models/payment.model').SetupIntentResponse>;
  abstract getPaymentMethods(): Observable<import('../models/payment.model').PaymentMethodItem[]>;
  abstract deletePaymentMethod(id: string): Observable<{ message: string }>;
}


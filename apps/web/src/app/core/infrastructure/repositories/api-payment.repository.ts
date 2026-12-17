import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';
import { PaymentRepository } from '../../domain/repositories/payment.repository';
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
} from '../../domain/models/payment.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiPaymentRepository extends PaymentRepository {
  private readonly api = inject(ApiClient);

  processPayment(paymentData: any): Observable<Payment> {
    const body = {
      session_id: paymentData.session_id ?? paymentData.sessionId ?? '',
      mentor_id: paymentData.mentor_id ?? paymentData.mentorId ?? '',
      amount_cents: paymentData.amount_cents ?? paymentData.amountCents ?? 0,
      currency: paymentData.currency || 'USD',
      coupon_code: paymentData.coupon_code ?? paymentData.couponCode ?? undefined
    };
    return this.api.post<Payment>('/payments', body);
  }

  createCheckoutSession(request: CheckoutSessionRequest): Observable<CheckoutSessionResponse> {
    const reqAny = request as any;
    const body = {
      session_id: reqAny.session_id ?? reqAny.sessionId ?? reqAny.itemId ?? '',
      mentor_id: reqAny.mentor_id ?? reqAny.mentorId ?? '',
      amount_cents: reqAny.amount_cents ?? reqAny.amountCents ?? reqAny.priceCents ?? 0,
      currency: reqAny.currency || 'USD',
      success_url: reqAny.success_url ?? reqAny.successUrl ?? '',
      cancel_url: reqAny.cancel_url ?? reqAny.cancelUrl ?? ''
    };
    return this.api.post<any>('/payments/checkout-session', body).pipe(
      map(res => {
        const d = res?.data ?? res ?? {};
        return {
          ...d,
          checkoutUrl: d.checkout_url ?? d.checkoutUrl ?? '',
          sessionId: d.session_id ?? d.sessionId ?? ''
        } as CheckoutSessionResponse;
      })
    );
  }

  getUserPayments(): Observable<Payment[]> {
    return this.api.get<any>('/payments/my').pipe(
      map(res => {
        const d = res?.data ?? res;
        return Array.isArray(d) ? d : [];
      })
    );
  }

  getPaymentById(id: string): Observable<Payment> {
    return this.api.get<Payment>(`/payments/${id}`);
  }

  getInvoice(paymentId: string): Observable<any> {
    return this.api.get<any>(`/payments/invoices/${paymentId}`);
  }

  downloadInvoicePDF(paymentId: string): Observable<Blob> {
    return this.api.get<Blob>(`/payments/${paymentId}/invoice.pdf`, { responseType: 'blob' as any });
  }

  downloadReimbursementPacket(paymentId: string, info?: { employeeId?: string; department?: string; justification?: string }): Observable<Blob> {
    return this.api.post<Blob>(`/payments/${paymentId}/reimbursement-packet`, {
      employee_id: info?.employeeId || '',
      department: info?.department || '',
      justification: info?.justification || ''
    }, { responseType: 'blob' as any });
  }

  releaseEscrow(sessionId: string): Observable<EscrowStatus> {
    return this.api.post<EscrowStatus>(`/payments/escrow/${sessionId}/release`, {});
  }

  refundEscrow(sessionId: string): Observable<EscrowStatus> {
    return this.api.post<EscrowStatus>(`/payments/escrow/${sessionId}/refund`, {});
  }

  convertCurrency(amount: number, fromCurrency: string, toCurrency: string): Observable<{ convertedAmount: number; rate: number }> {
    return this.api.post<any>('/payments/convert', {
      amount_cents: amount,
      from_currency: fromCurrency,
      to_currency: toCurrency
    }).pipe(
      map(res => {
        const d = res?.data ?? res ?? {};
        return {
          convertedAmount: d.converted_amount_cents ?? d.convertedAmount ?? amount,
          rate: d.exchange_rate ?? d.rate ?? 1
        };
      })
    );
  }

  getMenteeExpenditure(): Observable<MenteeExpenditure> {
    return this.api.get<any>('/payments/mentee/expenditure').pipe(
      map(res => {
        const d = res?.data ?? res ?? {};
        return {
          totalSpentCents: d.total_spent_cents ?? d.totalSpentCents ?? 0,
          thisMonthSpentCents: d.this_month_spent_cents ?? d.thisMonthSpentCents ?? 0,
          activeSessionsCount: d.active_sessions_count ?? d.activeSessionsCount ?? 0,
          completedSessionsCount: d.completed_sessions_count ?? d.completedSessionsCount ?? 0,
          monthlyBreakdown: d.monthly_breakdown ?? d.monthlyBreakdown ?? []
        } as MenteeExpenditure;
      })
    );
  }

  getMentorEarnings(): Observable<MentorEarnings> {
    return this.api.get<any>('/payments/mentor/earnings').pipe(
      map(res => {
        const d = res?.data ?? res ?? {};
        return {
          availableBalanceCents: d.available_payout_cents ?? d.availableBalanceCents ?? 0,
          pendingEscrowCents: d.held_in_escrow_cents ?? d.pendingEscrowCents ?? 0,
          lifetimeEarningsCents: d.total_earnings_cents ?? d.lifetimeEarningsCents ?? 0,
          completedSessions: d.completed_sessions ?? 0,
          currency: d.currency || 'USD'
        } as MentorEarnings;
      })
    );
  }

  requestPayout(amountCents: number): Observable<{ payoutId: string; status: string }> {
    return this.api.post<any>('/payments/mentor/payout', {
      amount_cents: amountCents,
      payout_method: 'stripe_connect'
    }).pipe(
      map(res => res?.data ?? res)
    );
  }

  getPayouts(): Observable<any[]> {
    return this.api.get<any>('/payments/mentor/payouts').pipe(
      map(res => {
        const raw = res?.data ?? res;
        const list = Array.isArray(raw) ? raw : [];
        return list.map(p => ({
          id: p.id || '',
          amountCents: p.amount_cents ?? p.amountCents ?? 0,
          currency: p.currency || 'USD',
          status: p.status || 'completed',
          destination: p.payout_destination || p.payoutDestination || 'Stripe Connect',
          method: p.payout_method || 'direct_deposit',
          date: p.created_at ? new Date(p.created_at).toLocaleDateString('en-US', { month: 'short', day: 'numeric' }) : 'Recent'
        }));
      })
    );
  }

  getMentorMembershipTiers(mentorId: string): Observable<MembershipTier[]> {
    return this.api.get<any>(`/mentors/${mentorId}/membership-tiers`).pipe(
      map(res => (Array.isArray(res) ? res : (Array.isArray(res?.data) ? res.data : [])))
    );
  }

  createMembershipTier(mentorId: string, tier: { name: string; price_cents: number; interval: string; perks: string }): Observable<MembershipTier> {
    return this.api.post<any>(`/mentors/${mentorId}/membership-tiers`, tier).pipe(
      map(res => res?.data ?? res)
    );
  }

  deleteMembershipTier(mentorId: string, tierId: string): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>(`/mentors/${mentorId}/membership-tiers/${tierId}`);
  }

  subscribeToTier(tierId: string): Observable<TierSubscription> {
    return this.api.post<any>(`/mentors/membership-tiers/${tierId}/subscribe`, {}).pipe(
      map(res => res?.data ?? res)
    );
  }

  getMyTierSubscriptions(): Observable<TierSubscription[]> {
    return this.api.get<any>('/mentors/memberships/me').pipe(
      map(res => (Array.isArray(res) ? res : (Array.isArray(res?.data) ? res.data : [])))
    );
  }

  getSubscriptionPlans(activeOnly = true): Observable<SubscriptionPlanItem[]> {
    return this.api.get<any>(`/subscriptions/plans${activeOnly ? '?active=true' : ''}`).pipe(
      map(res => Array.isArray(res) ? res : (Array.isArray(res?.data) ? res.data : []))
    );
  }

  getUserSubscription(): Observable<UserSubscription> {
    return this.api.get<any>('/payments/subscriptions/me').pipe(
      map(res => res?.data ?? res)
    );
  }

  subscribe(tier: string, paymentMethodId?: string): Observable<UserSubscription> {
    return this.api.post<any>('/payments/subscriptions', { tier, payment_intent_id: paymentMethodId }).pipe(
      map(res => res?.data ?? res)
    );
  }

  cancelSubscription(): Observable<{ success: boolean; message: string }> {
    return this.api.post<any>('/payments/subscriptions/cancel', {}).pipe(
      map(res => res?.data ?? res)
    );
  }

  subscribeNewsletter(email: string): Observable<{ success: boolean; message: string }> {
    return this.api.post<{ success: boolean; message: string }>('/newsletter/subscribe', { email });
  }

  getSurgePricingRules(mentorId: string): Observable<SurgePricingRule[]> {
    return this.api.get<SurgePricingRule[]>(`/mentors/${mentorId}/surge-pricing`);
  }

  saveSurgePricingRule(rule: Partial<SurgePricingRule>): Observable<SurgePricingRule> {
    return this.api.post<SurgePricingRule>(`/mentors/${rule.mentorId}/surge-pricing`, rule);
  }

  createCoupon(coupon: PromoCoupon): Observable<PromoCoupon> {
    return this.api.post<PromoCoupon>('/payments/coupons', coupon);
  }

  validateCoupon(code: string): Observable<{ valid: boolean; discountAmountCents?: number; discountPercent?: number }> {
    return this.api.post<{ valid: boolean; discountAmountCents?: number; discountPercent?: number }>('/payments/coupons/validate', { code });
  }

  giftSession(voucher: Partial<GiftVoucher>): Observable<GiftVoucher> {
    return this.api.post<GiftVoucher>('/payments/gift', voucher);
  }

  redeemGift(code: string): Observable<{ success: boolean; creditAmountCents: number }> {
    return this.api.post<{ success: boolean; creditAmountCents: number }>('/payments/gift/redeem', { code });
  }

  getReferralInfo(): Observable<ReferralInfo> {
    return this.api.get<ReferralInfo>('/payments/referral/me');
  }

  applyReferral(code: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>('/payments/referral/apply', { code });
  }

  listContracts(): Observable<MilestoneContract[]> {
    return this.api.get<MilestoneContract[]>('/contracts');
  }

  getContract(id: string): Observable<MilestoneContract> {
    return this.api.get<MilestoneContract>(`/contracts/${id}`);
  }

  createContract(contract: Partial<MilestoneContract>): Observable<MilestoneContract> {
    return this.api.post<MilestoneContract>('/contracts', contract);
  }

  submitMilestoneProof(milestoneId: string, proofUrl: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/contracts/milestones/${milestoneId}/submit`, { proof_of_work_url: proofUrl });
  }

  releaseMilestone(milestoneId: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/contracts/milestones/${milestoneId}/release`, {});
  }

  listRetainers(): Observable<MentorshipRetainer[]> {
    return this.api.get<MentorshipRetainer[]>('/retainers');
  }

  subscribeRetainer(retainer: Partial<MentorshipRetainer>): Observable<MentorshipRetainer> {
    return this.api.post<MentorshipRetainer>('/retainers', retainer);
  }

  cancelRetainer(retainerId: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/retainers/${retainerId}/cancel`, {});
  }

  // Stripe Connect & Zero-Card Payment Methods
  getStripeConnectStatus(): Observable<import('../../domain/models/payment.model').StripeConnectStatus> {
    return this.api.get<any>('/payments/mentor/connect/status').pipe(
      map(res => res?.data ?? res)
    );
  }

  startStripeConnectOnboarding(returnUrl?: string, refreshUrl?: string): Observable<import('../../domain/models/payment.model').StripeConnectStatus> {
    return this.api.post<any>('/payments/mentor/connect/onboard', {
      return_url: returnUrl,
      refresh_url: refreshUrl
    }).pipe(
      map(res => res?.data ?? res)
    );
  }

  getStripeDashboardUrl(): Observable<{ url: string }> {
    return this.api.get<any>('/payments/mentor/connect/dashboard').pipe(
      map(res => res?.data ?? res)
    );
  }

  getStripeSetupIntent(email?: string, name?: string): Observable<import('../../domain/models/payment.model').SetupIntentResponse> {
    return this.api.post<any>('/payments/setup-intent', { email, name }).pipe(
      map(res => res?.data ?? res)
    );
  }

  getPaymentMethods(): Observable<import('../../domain/models/payment.model').PaymentMethodItem[]> {
    return this.api.get<any>('/payments/payment-methods').pipe(
      map(res => {
        const raw = res?.data ?? res;
        return Array.isArray(raw) ? raw : [];
      })
    );
  }

  deletePaymentMethod(id: string): Observable<{ message: string }> {
    return this.api.delete<any>(`/payments/payment-methods/${id}`).pipe(
      map(res => res?.data ?? res)
    );
  }
}


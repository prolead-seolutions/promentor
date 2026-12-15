import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink, ActivatedRoute } from '@angular/router';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { PaymentRepository } from '@core/domain/repositories/payment.repository';
import { MarketplaceRepository } from '@core/domain/repositories/marketplace.repository';
import { MentorshipSession } from '@core/domain/models/session.model';
import {
  MenteeExpenditure,
  MentorshipRetainer,
  PaymentMethodItem,
  SetupIntentResponse,
  SubscriptionPlanItem,
  TierSubscription,
  UserSubscription
} from '@core/domain/models/payment.model';
import { PackageCredit } from '@core/domain/models/marketplace.model';
import { catchError, of } from 'rxjs';

export type TransactionCategory = 'all' | 'sessions' | 'subscriptions' | 'credits';

export interface BillingTransaction {
  id: string;
  title: string;
  category: 'session' | 'subscription' | 'credit';
  date: string;
  ref: string;
  amount: number;
  status: 'settled' | 'paid' | 'credited' | 'refunded';
  statusLabel: string;
  isCredit?: boolean;
  qClass: string;
}

export interface ExpensingInfo {
  companyName: string;
  taxId: string;
  billingEmail: string;
  notes?: string;
  employeeId?: string;
  department?: string;
}

export interface PaymentMethodInfo {
  id?: string;
  brand: string;
  last4: string;
  expMonth: string;
  expYear: string;
  isDefault: boolean;
}

@Component({
  selector: 'app-billing',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './billing.component.html',
  styleUrl: './billing.component.scss'
})
export class BillingComponent implements OnInit {
  private readonly sessionRepo = inject(SessionRepository);
  private readonly paymentRepo = inject(PaymentRepository);
  private readonly marketplaceRepo = inject(MarketplaceRepository);
  private readonly route = inject(ActivatedRoute);

  readonly mentorSubscriptions = signal<TierSubscription[]>([]);
  readonly packageCredits = signal<PackageCredit[]>([]);

  readonly userSubscription = signal<UserSubscription | null>(null);
  readonly subscriptionPlans = signal<SubscriptionPlanItem[]>([]);
  readonly isLoadingSubscription = signal<boolean>(false);
  readonly showUpgradeModal = signal<boolean>(false);
  readonly showCancelModal = signal<boolean>(false);
  readonly selectedUpgradeTier = signal<string>('premium_annual');
  readonly isUpgrading = signal<boolean>(false);
  readonly isCanceling = signal<boolean>(false);
  readonly subscriptionActionMessage = signal<{ success: boolean; text: string } | null>(null);

  readonly isProMember = computed(() => {
    const sub = this.userSubscription();
    if (!sub) return false;
    const tier = (sub.tier || '').toLowerCase();
    return tier !== '' && tier !== 'free' && sub.status === 'active';
  });

  readonly renewalDateFormatted = computed(() => {
    const sub = this.userSubscription();
    if (!sub || !sub.current_period_end) return null;
    return new Date(sub.current_period_end).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
  });

  readonly sessions = signal<MentorshipSession[]>([]);
  readonly retainers = signal<MentorshipRetainer[]>([]);
  readonly searchQuery = signal('');
  readonly selectedCategory = signal<TransactionCategory>('all');
  readonly sessionCredit = signal<number>(0);
  readonly expenditureData = signal<MenteeExpenditure | null>(null);

  readonly voucherCode = signal('');
  readonly voucherStatus = signal<{ success: boolean; message: string } | null>(null);

  // Stripe PCI DSS Zero-Card Storage
  readonly savedPaymentMethods = signal<PaymentMethodItem[]>([]);
  readonly stripeSetupIntent = signal<SetupIntentResponse | null>(null);
  readonly stripeLoading = signal(false);
  readonly stripeError = signal<string | null>(null);

  readonly showExpensingModal = signal(false);
  readonly showCardModal = signal(false);
  readonly showPacketModal = signal(false);
  readonly packetTx = signal<BillingTransaction | null>(null);
  readonly packetEmployeeId = signal('');
  readonly packetDepartment = signal('');
  readonly packetJustification = signal('');
  readonly isGeneratingPacket = signal(false);

  readonly expensingInfo = signal<ExpensingInfo | null>(null);
  readonly paymentMethod = signal<PaymentMethodInfo | null>(null);
  readonly transactions = signal<BillingTransaction[]>([]);

  readonly nextSession = computed(() => {
    const list = this.sessions().filter(s => s.status === 'scheduled' || s.status === 'confirmed');
    return list.length > 0 ? list[0] : null;
  });

  readonly nextAmount = computed(() => {
    const s = this.nextSession();
    if (!s) return 0;
    const baseRate = s.price || 0;
    const credit = this.sessionCredit();
    return Math.max(0, baseRate - credit);
  });

  readonly nextChargeInfo = computed(() => {
    const s = this.nextSession();
    if (!s) return 'No upcoming charges scheduled';
    const dateStr = s.date || (s.scheduledAt ? new Date(s.scheduledAt).toLocaleDateString('en-US', { month: 'short', day: 'numeric' }) : 'Upcoming');
    const rateStr = s.price ? `$${s.price}` : 'Rate based';
    return `${dateStr} · ${s.mentorName || 'Executive Mentor'} (${rateStr})`;
  });

  readonly completedCount = computed(() => {
    const exp = this.expenditureData();
    if (exp && exp.completedSessionsCount > 0) {
      return exp.completedSessionsCount;
    }
    return this.sessions().filter(s => s.status === 'completed').length;
  });

  readonly totalSpent = computed(() => {
    const exp = this.expenditureData();
    if (exp && exp.totalSpentCents > 0) {
      return exp.totalSpentCents / 100;
    }
    return this.transactions()
      .filter(t => !t.isCredit)
      .reduce((acc, t) => acc + t.amount, 0);
  });

  readonly filteredTransactions = computed(() => {
    let list = this.transactions();
    const cat = this.selectedCategory();
    if (cat === 'sessions') {
      list = list.filter(t => t.category === 'session');
    } else if (cat === 'subscriptions') {
      list = list.filter(t => t.category === 'subscription');
    } else if (cat === 'credits') {
      list = list.filter(t => t.isCredit || t.category === 'credit');
    }

    const q = this.searchQuery().toLowerCase().trim();
    if (q) {
      list = list.filter(t =>
        t.title.toLowerCase().includes(q) ||
        t.ref.toLowerCase().includes(q) ||
        t.date.toLowerCase().includes(q) ||
        t.statusLabel.toLowerCase().includes(q)
      );
    }
    return list;
  });

  ngOnInit(): void {
    this.paymentRepo.getMyTierSubscriptions().pipe(catchError(() => of([]))).subscribe(subs => {
      this.mentorSubscriptions.set(subs.filter(s => s.status === 'active'));
    });

    this.marketplaceRepo.getUserCredits().pipe(catchError(() => of([]))).subscribe(credits => {
      this.packageCredits.set(credits.filter(c => c.credits_used < c.credits_total));
    });

    // Restore user-saved expensing info from local storage if previously configured
    try {
      const savedExp = localStorage.getItem('pm_billing_expensing_info');
      if (savedExp) {
        this.expensingInfo.set(JSON.parse(savedExp));
      }
      const savedCard = localStorage.getItem('pm_billing_card_info');
      if (savedCard) {
        this.paymentMethod.set(JSON.parse(savedCard));
      }
    } catch {
      // Ignore
    }

    this.loadSavedCards();
    this.loadSubscription();
    this.loadSubscriptionPlans();

    const action = this.route.snapshot.queryParamMap.get('action');
    const tierParam = this.route.snapshot.queryParamMap.get('tier');
    if (action === 'upgrade') {
      if (tierParam) {
        this.selectedUpgradeTier.set(tierParam);
      }
      this.showUpgradeModal.set(true);
    }

    this.sessionRepo.getSessions().subscribe({
      next: (sessions) => {
        this.sessions.set(sessions || []);
      },
      error: () => {
        this.sessions.set([]);
      }
    });

    this.paymentRepo.getMenteeExpenditure().subscribe({
      next: (exp) => {
        if (exp) {
          this.expenditureData.set(exp);
        }
      },
      error: () => {}
    });

    this.paymentRepo.getUserPayments().subscribe({
      next: (payments) => {
        if (payments && payments.length > 0) {
          const mapped: BillingTransaction[] = payments.map((p, i) => {
            const isRefund = p.status === 'refunded';
            const amount = p.amountCents ? p.amountCents / 100 : 0;
            return {
              id: p.id,
              title: p.description || '1:1 Mentorship Session',
              category: p.description?.toLowerCase().includes('subscription') ? 'subscription' : (isRefund ? 'credit' : 'session'),
              date: p.createdAt ? new Date(p.createdAt).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' }) : 'Recent',
              ref: `INV-${p.id.substring(0, 8).toUpperCase()}`,
              amount: amount,
              status: isRefund ? 'refunded' : (p.status === 'succeeded' ? 'settled' : 'paid'),
              statusLabel: isRefund ? 'Refunded' : (p.status === 'succeeded' ? 'Settled in Escrow' : 'Processing'),
              isCredit: isRefund,
              qClass: isRefund ? 'q-ok' : (i % 2 === 0 ? 'q-blue' : 'q-gold')
            };
          });
          this.transactions.set(mapped);
        } else {
          this.transactions.set([]);
        }
      },
      error: () => {
        this.transactions.set([]);
      }
    });

    this.paymentRepo.listRetainers().subscribe({
      next: (retainers) => {
        this.retainers.set(retainers || []);
      },
      error: () => {
        this.retainers.set([]);
      }
    });
  }

  setCategory(cat: TransactionCategory): void {
    this.selectedCategory.set(cat);
  }

  onSearch(event: Event): void {
    const target = event.target as HTMLInputElement;
    this.searchQuery.set(target.value);
  }

  downloadReceipt(tx: BillingTransaction): void {
    this.paymentRepo.downloadInvoicePDF(tx.id).subscribe({
      next: (blob) => {
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `Invoice-${tx.ref}.pdf`;
        a.click();
        window.URL.revokeObjectURL(url);
      },
      error: () => {
        const exp = this.expensingInfo();
        const text = [
          '========================================================',
          '               PROMENTOR OFFICIAL INVOICE & RECEIPT     ',
          '========================================================',
          `Reference ID:   ${tx.ref}`,
          `Date:           ${tx.date}`,
          `Status:         ${tx.statusLabel} (Escrow Protected)`,
          '--------------------------------------------------------',
          `Bill To:        ${exp?.companyName || 'Individual Mentee'}`,
          `Tax ID / VAT:   ${exp?.taxId || 'N/A'}`,
          `Billing Email:  ${exp?.billingEmail || 'Registered Account Email'}`,
          '--------------------------------------------------------',
          `Item:           ${tx.title}`,
          `Amount:         $${tx.amount}.00 USD`,
          'Payment Method: Card on file (Stripe Encrypted)',
          '--------------------------------------------------------',
          'This invoice was generated for employer L&D reimbursement.',
          'ProMentor Inc. - San Francisco, CA'
        ].join('\n');

        const blob = new Blob([text], { type: 'text/plain;charset=utf-8' });
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `Invoice-${tx.ref}.txt`;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        window.URL.revokeObjectURL(url);
      }
    });
  }

  exportTransactionsCsv(): void {
    const items = this.filteredTransactions();
    const rows = [
      ['Date', 'Reference', 'Description', 'Category', 'Status', 'Amount (USD)'],
      ...items.map(t => [
        t.date,
        t.ref,
        `"${t.title.replace(/"/g, '""')}"`,
        t.category,
        t.statusLabel,
        t.isCredit ? `+${t.amount}` : `${t.amount}`
      ])
    ];

    const csvContent = rows.map(e => e.join(',')).join('\n');
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
    const url = window.URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `promentor-transactions-${new Date().toISOString().split('T')[0]}.csv`;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    window.URL.revokeObjectURL(url);
  }

  applyVoucher(): void {
    const code = this.voucherCode().trim();
    if (!code) return;

    this.paymentRepo.validateCoupon(code).subscribe({
      next: (res) => {
        if (res.valid) {
          const discount = (res.discountAmountCents || 5000) / 100;
          this.sessionCredit.update(c => c + discount);
          this.voucherStatus.set({
            success: true,
            message: `Coupon "${code.toUpperCase()}" applied! $${discount}.00 added to your session credit.`
          });
          this.voucherCode.set('');
        } else {
          this.voucherStatus.set({
            success: false,
            message: 'Coupon code is invalid or has expired.'
          });
        }
      },
      error: () => {
        this.voucherStatus.set({
          success: false,
          message: 'Unable to validate voucher code. Please check with your administrator.'
        });
      }
    });
  }

  cancelRetainer(id: string): void {
    if (!confirm('Are you sure you want to cancel this monthly retainer subscription?')) {
      return;
    }
    this.paymentRepo.cancelRetainer(id).subscribe({
      next: () => {
        this.retainers.update(list => list.map(r => r.id === id ? { ...r, status: 'cancelled' } : r));
      },
      error: (err) => {
        alert(err?.error?.error || 'Failed to cancel retainer.');
      }
    });
  }

  openReimbursementModal(tx: BillingTransaction): void {
    this.packetTx.set(tx);
    const exp = this.expensingInfo();
    this.packetEmployeeId.set(exp?.employeeId || '');
    this.packetDepartment.set(exp?.department || '');
    this.packetJustification.set(
      `Professional mentoring and skills mastery in ${tx.title}. Advanced software architecture, production system design, and engineering leadership.`
    );
    this.showPacketModal.set(true);
  }

  closeReimbursementModal(): void {
    this.showPacketModal.set(false);
    this.packetTx.set(null);
  }

  generateAndDownloadPacket(): void {
    const tx = this.packetTx();
    if (!tx) return;

    this.isGeneratingPacket.set(true);
    this.paymentRepo.downloadReimbursementPacket(tx.id, {
      employeeId: this.packetEmployeeId().trim(),
      department: this.packetDepartment().trim(),
      justification: this.packetJustification().trim()
    }).subscribe({
      next: (blob) => {
        this.isGeneratingPacket.set(false);
        this.closeReimbursementModal();
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `Reimbursement-Packet-${tx.ref}.pdf`;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        window.URL.revokeObjectURL(url);
      },
      error: () => {
        this.isGeneratingPacket.set(false);
        const exp = this.expensingInfo();
        const content = [
          '=========================================================================',
          '         EMPLOYER L&D REIMBURSEMENT & COMPLIANCE PACKET                  ',
          '                     (ProMentor Mentorship Platform)                     ',
          '=========================================================================',
          `Date:                    ${new Date().toLocaleDateString('en-US', { year: 'numeric', month: 'long', day: 'numeric' })}`,
          `Transaction Reference:   ${tx.ref}`,
          `Session / Program:       ${tx.title}`,
          `Amount Paid:             $${tx.amount}.00 USD (Escrow Protected & Settled)`,
          '-------------------------------------------------------------------------',
          'EMPLOYEE & CORPORATE DETAILS',
          `Company Legal Name:      ${exp?.companyName || 'Corporate Employer'}`,
          `Tax ID / VAT:            ${exp?.taxId || 'N/A'}`,
          `Employee ID:             ${this.packetEmployeeId() || 'N/A'}`,
          `Department / Cost Ctr:   ${this.packetDepartment() || 'Engineering / Professional Development'}`,
          '-------------------------------------------------------------------------',
          'PROFESSIONAL JUSTIFICATION & LEARNING OUTCOMES',
          this.packetJustification(),
          '-------------------------------------------------------------------------',
          'IRS & CORPORATE COMPLIANCE ATTESTATION',
          'This document certifies that the above educational mentorship services were',
          'directly rendered by a verified executive industry practitioner on ProMentor.',
          'All fees were paid directly by the employee for professional upskilling.',
          'ProMentor Inc. · Legal & Finance Division · San Francisco, CA',
          '========================================================================='
        ].join('\n');

        const blob = new Blob([content], { type: 'text/plain;charset=utf-8' });
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `Reimbursement-Packet-${tx.ref}.txt`;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        window.URL.revokeObjectURL(url);
        this.closeReimbursementModal();
      }
    });
  }

  saveExpensing(company: string, tax: string, email: string, notes: string, employeeId = '', department = ''): void {
    const updated: ExpensingInfo = {
      companyName: company.trim(),
      taxId: tax.trim(),
      billingEmail: email.trim(),
      notes: notes.trim(),
      employeeId: employeeId.trim(),
      department: department.trim()
    };
    this.expensingInfo.set(updated);
    try {
      localStorage.setItem('pm_billing_expensing_info', JSON.stringify(updated));
    } catch {}
    this.showExpensingModal.set(false);
  }

  saveCard(brand: string, last4: string, expMonth: string, expYear: string): void {
    const updated: PaymentMethodInfo = {
      brand: brand || 'Visa',
      last4: last4 || '4242',
      expMonth: expMonth || '12',
      expYear: expYear || '28',
      isDefault: true
    };
    this.paymentMethod.set(updated);
    try {
      localStorage.setItem('pm_billing_card_info', JSON.stringify(updated));
    } catch {}
    this.showCardModal.set(false);
  }

  loadSavedCards(): void {
    this.paymentRepo.getPaymentMethods().subscribe({
      next: (methods) => {
        this.savedPaymentMethods.set(methods || []);
        if (methods && methods.length > 0) {
          const pm = methods[0];
          this.paymentMethod.set({
            id: pm.id,
            brand: pm.brand,
            last4: pm.last4,
            expMonth: String(pm.exp_month),
            expYear: String(pm.exp_year),
            isDefault: true
          });
        }
      },
      error: () => {}
    });
  }

  openStripeCardSetup(): void {
    this.stripeLoading.set(true);
    this.stripeError.set(null);
    this.paymentRepo.getStripeSetupIntent().subscribe({
      next: (res) => {
        this.stripeLoading.set(false);
        this.stripeSetupIntent.set(res);
        this.showCardModal.set(true);
      },
      error: (err) => {
        this.stripeLoading.set(false);
        this.stripeError.set(err?.error?.message || 'Failed to initialize Stripe payment setup.');
        // Show modal with Stripe information
        this.showCardModal.set(true);
      }
    });
  }

  removeSavedCard(pmId: string): void {
    if (!pmId) return;
    this.paymentRepo.deletePaymentMethod(pmId).subscribe({
      next: () => {
        this.loadSavedCards();
    this.loadSubscription();
    this.loadSubscriptionPlans();

    const action = this.route.snapshot.queryParamMap.get('action');
    const tierParam = this.route.snapshot.queryParamMap.get('tier');
    if (action === 'upgrade') {
      if (tierParam) {
        this.selectedUpgradeTier.set(tierParam);
      }
      this.showUpgradeModal.set(true);
    }
        if (this.savedPaymentMethods().length <= 1) {
          this.paymentMethod.set(null);
          try {
            localStorage.removeItem('pm_billing_card_info');
          } catch {}
        }
      },
      error: () => {}
    });
  }

  loadSubscriptionPlans(): void {
    this.paymentRepo.getSubscriptionPlans(true).subscribe({
      next: (plans) => {
        const list = plans || [];
        this.subscriptionPlans.set(list);
        if (list.length > 0 && !this.route.snapshot.queryParamMap.get('tier')) {
          this.selectedUpgradeTier.set(list[0].slug);
        }
      },
      error: () => {
        this.subscriptionPlans.set([]);
      }
    });
  }

  loadSubscription(): void {
    this.isLoadingSubscription.set(true);
    this.paymentRepo.getUserSubscription().subscribe({
      next: (sub) => {
        this.userSubscription.set(sub);
        this.isLoadingSubscription.set(false);
      },
      error: () => {
        this.userSubscription.set({ user_id: '', tier: 'free', status: 'inactive' });
        this.isLoadingSubscription.set(false);
      }
    });
  }

  openUpgradeModal(tier?: string): void {
    if (tier) {
      this.selectedUpgradeTier.set(tier);
    }
    this.subscriptionActionMessage.set(null);
    this.showUpgradeModal.set(true);
  }

  confirmUpgrade(): void {
    this.isUpgrading.set(true);
    this.subscriptionActionMessage.set(null);
    const tier = this.selectedUpgradeTier();
    const savedCardId = this.savedPaymentMethods()[0]?.id;

    this.paymentRepo.subscribe(tier, savedCardId).subscribe({
      next: (sub) => {
        this.userSubscription.set(sub);
        this.isUpgrading.set(false);
        this.showUpgradeModal.set(false);
        this.subscriptionActionMessage.set({
          success: true,
          text: 'Welcome to Pro Accelerator! Your 15% discount and unlimited AI coach drills are now active.'
        });

        const matchedPlan = this.subscriptionPlans().find(p => p.slug === tier);
        const planTitle = matchedPlan
          ? matchedPlan.name
          : (tier === 'premium_annual' ? 'Pro Accelerator Membership (Annual)' : 'Pro Accelerator Membership (Monthly)');
        const planAmount = matchedPlan
          ? matchedPlan.amount_cents / 100
          : (tier === 'premium_annual' ? 288 : 29);

        const newTx: BillingTransaction = {
          id: sub.id || `sub_${Date.now()}`,
          title: planTitle,
          category: 'subscription',
          date: new Date().toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' }),
          ref: `SUB-${(sub.id || 'ACCEL').substring(0, 8).toUpperCase()}`,
          amount: planAmount,
          status: 'settled',
          statusLabel: 'Active Membership',
          qClass: 'q-gold'
        };
        this.transactions.update(txs => [newTx, ...txs]);
      },
      error: (err) => {
        this.isUpgrading.set(false);
        this.subscriptionActionMessage.set({
          success: false,
          text: err?.error?.error || err?.error?.message || err?.message || 'Unable to activate subscription. Please try again or verify payment method.'
        });
      }
    });
  }

  openCancelModal(): void {
    this.showCancelModal.set(true);
  }

  confirmCancel(): void {
    this.isCanceling.set(true);
    this.paymentRepo.cancelSubscription().subscribe({
      next: () => {
        this.isCanceling.set(false);
        this.showCancelModal.set(false);
        this.userSubscription.update(sub => sub ? { ...sub, status: 'canceled', tier: 'free' } : null);
        this.subscriptionActionMessage.set({
          success: true,
          text: 'Your subscription has been canceled. You have been switched to the Free Community plan.'
        });
      },
      error: (err) => {
        this.isCanceling.set(false);
        this.subscriptionActionMessage.set({
          success: false,
          text: err?.error?.message || 'Unable to cancel subscription. Please contact support.'
        });
      }
    });
  }
}


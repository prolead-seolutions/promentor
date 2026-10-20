import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { PaymentRepository } from '@core/domain/repositories/payment.repository';
import { MentorshipSession } from '@core/domain/models/session.model';
import { MenteeExpenditure } from '@core/domain/models/payment.model';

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
}

export interface PaymentMethodInfo {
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

  readonly sessions = signal<MentorshipSession[]>([]);
  readonly searchQuery = signal('');
  readonly selectedCategory = signal<TransactionCategory>('all');
  readonly sessionCredit = signal<number>(0);
  readonly expenditureData = signal<MenteeExpenditure | null>(null);

  readonly voucherCode = signal('');
  readonly voucherStatus = signal<{ success: boolean; message: string } | null>(null);

  readonly showExpensingModal = signal(false);
  readonly showCardModal = signal(false);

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
          `Bill To:        ${exp?.companyName || 'Individual Member'}`,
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

  saveExpensing(company: string, tax: string, email: string, notes: string): void {
    const updated: ExpensingInfo = {
      companyName: company.trim(),
      taxId: tax.trim(),
      billingEmail: email.trim(),
      notes: notes.trim()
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
}

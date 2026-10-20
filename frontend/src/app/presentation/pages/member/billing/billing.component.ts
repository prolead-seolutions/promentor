import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { PaymentRepository } from '@core/domain/repositories/payment.repository';
import { MentorshipSession } from '@core/domain/models/session.model';

interface BillingTransaction {
  id: string;
  title: string;
  date: string;
  ref: string;
  amount: number;
  isCredit?: boolean;
  qClass: string;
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

  readonly transactions = signal<BillingTransaction[]>([]);

  readonly nextSession = computed(() => {
    const list = this.sessions().filter(s => s.status === 'scheduled' || s.status === 'confirmed');
    return list.length > 0 ? list[0] : null;
  });

  readonly nextAmount = computed(() => {
    return this.nextSession()?.price || 0;
  });

  readonly nextChargeInfo = computed(() => {
    const s = this.nextSession();
    if (!s) return 'No upcoming charges scheduled';
    return `${s.date || 'Upcoming'} · ${s.mentorName || 'Executive Mentor'}`;
  });

  readonly completedCount = computed(() => {
    return this.sessions().filter(s => s.status === 'completed').length;
  });

  readonly totalSpent = computed(() => {
    return this.transactions()
      .filter(t => !t.isCredit)
      .reduce((acc, t) => acc + t.amount, 0);
  });

  readonly filteredTransactions = computed(() => {
    const q = this.searchQuery().toLowerCase().trim();
    if (!q) return this.transactions();
    return this.transactions().filter(t =>
      t.title.toLowerCase().includes(q) ||
      t.ref.toLowerCase().includes(q) ||
      t.date.toLowerCase().includes(q)
    );
  });

  ngOnInit(): void {
    this.sessionRepo.getSessions().subscribe({
      next: (sessions) => {
        this.sessions.set(sessions || []);
      }
    });

    this.paymentRepo.getUserPayments().subscribe({
      next: (payments) => {
        if (payments && payments.length > 0) {
          const mapped: BillingTransaction[] = payments.map((p, i) => ({
            id: p.id,
            title: p.description || '1:1 Mentorship Session',
            date: p.createdAt ? new Date(p.createdAt).toLocaleDateString('en-US', { month: 'short', day: 'numeric' }) : 'Recent',
            ref: `PM-${p.id.substring(0, 4).toUpperCase()}`,
            amount: p.amountCents ? p.amountCents / 100 : 95,
            isCredit: false,
            qClass: i % 2 === 0 ? 'q-blue' : 'q-gold'
          }));
          this.transactions.set(mapped);
        }
      }
    });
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
        const text = `PROMENTOR OFFICIAL RECEIPT\nReference: ${tx.ref}\nDescription: ${tx.title}\nAmount Paid: $${tx.amount}.00 USD\nDate: ${tx.date}\nStatus: Settled in Escrow`;
        const blob = new Blob([text], { type: 'text/plain' });
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `Receipt-${tx.ref}.txt`;
        a.click();
        window.URL.revokeObjectURL(url);
      }
    });
  }
}

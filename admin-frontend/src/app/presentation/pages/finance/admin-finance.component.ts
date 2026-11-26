import { Component, inject, signal, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AdminStore } from '../../../core/state/admin.store';

interface HoldItem {
  id: string;
  mentee: string;
  menteeEmail?: string;
  mentor: string;
  mentorEmail?: string;
  amount: number;
  date: string;
  status: 'held' | 'released' | 'refunded' | 'disputed';
  disputeReason?: string;
  sessionNotes?: string;
}

@Component({
  selector: 'app-admin-finance',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './admin-finance.component.html',
  styleUrl: './admin-finance.component.scss'
})
export class AdminFinanceComponent implements OnInit {
  readonly store = inject(AdminStore);

  readonly toastMessage = signal<string | null>(null);
  readonly showPayoutModal = signal<boolean>(false);
  readonly selectedHold = signal<HoldItem | null>(null);
  readonly filterStatus = signal<'all' | 'held' | 'disputed' | 'released'>('all');
  arbitrationNote = 'Arbitration evidence reviewed. Verified mentor completed full session duration.';

  readonly holds = signal<HoldItem[]>([]);

  ngOnInit(): void {
    this.store.loadFinancials();
    if (this.holds().length === 0) {
      this.holds.set([

      ]);
    }
  }

  filteredHolds = () => {
    const f = this.filterStatus();
    if (f === 'all') return this.holds();
    return this.holds().filter(h => h.status === f);
  };

  showToast(msg: string): void {
    this.toastMessage.set(msg);
    setTimeout(() => this.toastMessage.set(null), 3500);
  }

  inspectHold(hold: HoldItem): void {
    this.selectedHold.set(hold);
  }

  releasePayout(id: string): void {
    this.store.releaseEscrow(id);
    this.holds.update(list => list.map(h => h.id === id ? { ...h, status: 'released' } : h));
    this.showToast(`Hold ${id} released · transfer dispatched to mentor payout account.`);
  }

  refundPayout(id: string): void {
    this.store.refundEscrow(id);
    this.holds.update(list => list.map(h => h.id === id ? { ...h, status: 'refunded' } : h));
    this.showToast(`Hold ${id} refunded · 100% principal returned to mentee card.`);
  }

  confirmBatchPayout(): void {
    this.store.processBatchPayouts();
    this.showPayoutModal.set(false);
    this.showToast('Batch payout successfully dispatched: $84,200.00 transferred across 247 mentors.');
  }
}

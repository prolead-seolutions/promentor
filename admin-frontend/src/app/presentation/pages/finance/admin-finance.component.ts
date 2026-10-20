import { Component, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { AdminStore } from '../../../core/state/admin.store';

interface HoldItem {
  id: string;
  mentee: string;
  mentor: string;
  amount: number;
  date: string;
  status: string;
}

@Component({
  selector: 'app-admin-finance',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="finance-view">
      <div class="view-header">
        <div>
          <span class="mono-k">LEDGER &amp; SETTLEMENTS</span>
          <h1>Escrow &amp; Platform <span class="serif-i text-burgundy">treasury.</span></h1>
          <p>Multi-party escrow holds, automated batch payouts, and commission fee ledger.</p>
        </div>
        <button type="button" class="btn btn-burgundy" (click)="store.processBatchPayouts()">
          &#9889; Batch Release All Payouts
        </button>
      </div>

      <div class="treasury-cards">
        <div class="t-card">
          <span class="t-title">ACTIVE ESCROW BALANCE</span>
          <span class="t-val">\${{ (store.financials().totalEscrowCents / 100) | number:'1.2-2' }}</span>
          <span class="t-sub">Guaranteed holds awaiting session completion</span>
        </div>
        <div class="t-card">
          <span class="t-title">PENDING MENTOR DISBURSEMENTS</span>
          <span class="t-val text-emerald">\${{ (store.financials().pendingPayoutsCents / 100) | number:'1.2-2' }}</span>
          <span class="t-sub">Verified sessions ready for Stripe Connect transfer</span>
        </div>
        <div class="t-card">
          <span class="t-title">MONTHLY PLATFORM TAKE (15%)</span>
          <span class="t-val text-gold">\${{ (store.financials().netRevenueCents / 100) | number:'1.2-2' }}</span>
          <span class="t-sub">Gross commission income</span>
        </div>
      </div>

      <div class="panel-card" style="margin-top: 2rem;">
        <div class="panel-head">
          <h3>Active Escrow Holds</h3>
          <span class="badge badge-emerald">Realtime Escrow</span>
        </div>
        <table class="data-table">
          <thead>
            <tr>
              <th>Session ID</th>
              <th>Mentee</th>
              <th>Mentor</th>
              <th>Amount</th>
              <th>Release Date</th>
              <th>Status</th>
              <th style="text-align: right;">Arbitration</th>
            </tr>
          </thead>
          <tbody>
            @for (h of holds(); track h.id) {
              <tr>
                <td class="font-mono">{{ h.id }}</td>
                <td>{{ h.mentee }}</td>
                <td>{{ h.mentor }}</td>
                <td class="font-mono"><strong>\${{ h.amount | number:'1.2-2' }}</strong></td>
                <td>{{ h.date }}</td>
                <td>
                  @if (h.status === 'held') {
                    <span class="badge badge-gold">Held in Escrow</span>
                  } @else if (h.status === 'released') {
                    <span class="badge badge-emerald">&#10003; Released</span>
                  } @else {
                    <span class="badge badge-burgundy">Refunded</span>
                  }
                </td>
                <td style="text-align: right;">
                  @if (h.status === 'held') {
                    <div style="display:flex;gap:8px;justify-content:flex-end;">
                      <button type="button" class="btn btn-outline btn-sm" (click)="releasePayout(h.id)">Release Payout</button>
                      <button type="button" class="btn btn-sm" style="border:1px solid #f87171;color:#f87171;" (click)="refundPayout(h.id)">Refund</button>
                    </div>
                  } @else {
                    <span class="text-muted">Settled</span>
                  }
                </td>
              </tr>
            }
          </tbody>
        </table>
      </div>
    </div>
  `,
  styles: [`
    .finance-view { max-width: 1400px; margin: 0 auto; }
    .view-header { display: flex; align-items: flex-start; justify-content: space-between; margin-bottom: 2rem; }
    h1 { font-size: 1.85rem; font-weight: 700; color: #fff; margin: 0.35rem 0; }
    .text-burgundy { color: var(--burgundy-glow); }
    p { color: var(--text-secondary); font-size: 0.9rem; }
    .treasury-cards { display: grid; grid-template-columns: repeat(3, 1fr); gap: 1.25rem; }
    .t-card { background: var(--bg-card); border: 1px solid var(--border-subtle); border-radius: 10px; padding: 1.5rem; display: flex; flex-direction: column; }
    .t-title { font-size: 0.68rem; font-family: var(--font-mono); color: var(--text-muted); letter-spacing: 0.08em; }
    .t-val { font-size: 2rem; font-weight: 700; color: #fff; font-family: var(--font-mono); margin: 0.5rem 0 0.25rem 0; }
    .t-sub { font-size: 0.75rem; color: var(--text-secondary); }
    .panel-card { background: var(--bg-card); border: 1px solid var(--border-subtle); border-radius: 10px; padding: 1.5rem; }
    .panel-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1.25rem; h3 { color: #fff; font-size: 1.1rem; } }
    .data-table { width: 100%; border-collapse: collapse; font-size: 0.82rem; }
    th { text-align: left; padding: 0.75rem 1rem; color: var(--text-muted); font-family: var(--font-mono); font-size: 0.7rem; border-bottom: 1px solid var(--border-subtle); }
    td { padding: 0.85rem 1rem; border-bottom: 1px solid var(--border-subtle); color: var(--text-primary); }
    .font-mono { font-family: var(--font-mono); }
    .text-emerald { color: #4cd98b; }
    .text-gold { color: var(--gold-accent); }
    .text-muted { color: var(--text-muted); font-size: 0.75rem; }
  `]
})
export class AdminFinanceComponent {
  readonly store = inject(AdminStore);

  readonly holds = signal<HoldItem[]>([
    { id: 'sess-escrow-001', mentee: 'Jordan Miles', mentor: 'Maya Chen', amount: 240, date: 'Tomorrow, 11:00 AM', status: 'held' },
    { id: 'sess-escrow-002', mentee: 'Jordan Miles', mentor: 'Alex Rivera', amount: 260, date: 'In 3 days', status: 'held' },
    { id: 'sess-escrow-003', mentee: 'Jordan Miles', mentor: 'Afari Samuel', amount: 210, date: '2 days ago', status: 'released' }
  ]);

  releasePayout(id: string): void {
    this.store.releaseEscrow(id);
    this.holds.update(list => list.map(h => h.id === id ? { ...h, status: 'released' } : h));
  }

  refundPayout(id: string): void {
    this.store.refundEscrow(id);
    this.holds.update(list => list.map(h => h.id === id ? { ...h, status: 'refunded' } : h));
  }
}

import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { PaymentRepository } from '../../../../core/domain/repositories/payment.repository';
import { SessionRepository } from '../../../../core/domain/repositories/session.repository';
import { MentorEarnings, StripeConnectStatus } from '../../../../core/domain/models/payment.model';
import { MentorshipSession } from '../../../../core/domain/models/session.model';

@Component({
  selector: 'app-mentor-earnings',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './earnings.component.html',
  styleUrl: './earnings.component.scss'
})
export class MentorEarningsComponent implements OnInit {
  private readonly paymentRepo = inject(PaymentRepository);
  private readonly sessionRepo = inject(SessionRepository);

  readonly loading = signal(true);
  readonly earnings = signal<MentorEarnings | null>(null);
  readonly payouts = signal<any[]>([]);
  readonly recentSessions = signal<MentorshipSession[]>([]);

  // Stripe Connect State
  readonly stripeConnectStatus = signal<StripeConnectStatus | null>(null);
  readonly connectLoading = signal(false);
  readonly connectError = signal<string | null>(null);

  // Payout request modal
  readonly payoutModalOpen = signal(false);
  readonly payoutAmount = signal<number>(0);
  readonly payoutSubmitting = signal(false);
  readonly payoutSuccessMsg = signal<string | null>(null);
  readonly payoutErrorMsg = signal<string | null>(null);

  readonly statementDownloaded = signal<boolean>(false);

  ngOnInit(): void {
    this.loadData();
    this.loadConnectStatus();
  }

  loadConnectStatus(): void {
    this.paymentRepo.getStripeConnectStatus().subscribe({
      next: (status) => this.stripeConnectStatus.set(status),
      error: () => this.stripeConnectStatus.set(null)
    });
  }

  connectStripe(): void {
    this.connectLoading.set(true);
    this.connectError.set(null);
    const returnUrl = window.location.origin + '/mentor/earnings?connect_success=true';
    const refreshUrl = window.location.origin + '/mentor/earnings?connect_refresh=true';

    this.paymentRepo.startStripeConnectOnboarding(returnUrl, refreshUrl).subscribe({
      next: (res) => {
        this.connectLoading.set(false);
        if (res?.onboard_url) {
          window.location.href = res.onboard_url;
        } else {
          this.loadConnectStatus();
        }
      },
      error: (err) => {
        this.connectLoading.set(false);
        this.connectError.set(err?.error?.message || err?.message || 'Failed to initiate Stripe Connect onboarding.');
      }
    });
  }

  openStripeDashboard(): void {
    this.connectLoading.set(true);
    this.paymentRepo.getStripeDashboardUrl().subscribe({
      next: (res) => {
        this.connectLoading.set(false);
        if (res?.url) {
          window.open(res.url, '_blank');
        }
      },
      error: (err) => {
        this.connectLoading.set(false);
        this.connectError.set(err?.error?.message || 'Could not generate Stripe Dashboard link.');
      }
    });
  }

  loadData(): void {
    this.loading.set(true);

    this.paymentRepo.getMentorEarnings().subscribe({
      next: (data) => {
        this.earnings.set(data);
        this.loading.set(false);
      },
      error: () => {
        // Fallback calculation from sessions if direct earnings endpoint encounters fresh state
        this.fallbackFromSessions();
      }
    });

    this.paymentRepo.getPayouts().subscribe({
      next: (list) => this.payouts.set(list),
      error: () => this.payouts.set([])
    });

    this.sessionRepo.getSessions(undefined, 'mentor').subscribe({
      next: (sessions) => {
        this.recentSessions.set(sessions.slice(0, 5));
      },
      error: () => this.recentSessions.set([])
    });
  }

  private fallbackFromSessions(): void {
    this.sessionRepo.getSessions(undefined, 'mentor').subscribe({
      next: (sessions) => {
        const completed = sessions.filter(s => s.status === 'completed');
        const scheduled = sessions.filter(s => s.status === 'scheduled');
        const lifetime = completed.reduce((sum, s) => sum + (s.priceCents || 0), 0);
        const escrow = scheduled.reduce((sum, s) => sum + (s.priceCents || 0), 0);

        this.earnings.set({
          availableBalanceCents: lifetime > 0 ? lifetime : 0,
          pendingEscrowCents: escrow,
          lifetimeEarningsCents: lifetime,
          completedSessions: completed.length,
          currency: 'USD'
        });
        this.loading.set(false);
      },
      error: () => {
        this.earnings.set({
          availableBalanceCents: 0,
          pendingEscrowCents: 0,
          lifetimeEarningsCents: 0,
          completedSessions: 0,
          currency: 'USD'
        });
        this.loading.set(false);
      }
    });
  }

  openPayoutModal(): void {
    const avail = (this.earnings()?.availableBalanceCents || 0) / 100;
    this.payoutAmount.set(avail > 0 ? avail : 50);
    this.payoutSuccessMsg.set(null);
    this.payoutErrorMsg.set(null);
    this.payoutModalOpen.set(true);
  }

  closePayoutModal(): void {
    this.payoutModalOpen.set(false);
  }

  submitPayout(): void {
    const amount = this.payoutAmount();
    if (amount <= 0) {
      this.payoutErrorMsg.set('Please enter a valid payout amount.');
      return;
    }

    const available = (this.earnings()?.availableBalanceCents || 0) / 100;
    if (available > 0 && amount > available) {
      this.payoutErrorMsg.set(`Amount cannot exceed available balance of $${available.toFixed(2)}.`);
      return;
    }

    this.payoutSubmitting.set(true);
    this.payoutErrorMsg.set(null);

    const amountCents = Math.round(amount * 100);
    this.paymentRepo.requestPayout(amountCents).subscribe({
      next: () => {
        this.payoutSubmitting.set(false);
        this.payoutSuccessMsg.set(`Payout of $${amount.toFixed(2)} requested successfully.`);
        setTimeout(() => {
          this.closePayoutModal();
          this.loadData();
        }, 1200);
      },
      error: (err) => {
        this.payoutSubmitting.set(false);
        const msg = err?.error?.error || err?.error?.message || err?.message || 'Payout request failed. Please check your available balance and payout settings.';
        this.payoutErrorMsg.set(msg);
      }
    });
  }

  downloadStatement(): void {
    const e = this.earnings();
    const sessions = this.recentSessions();
    const dateStr = new Date().toLocaleDateString('en-US', { year: 'numeric', month: 'long', day: 'numeric' });

    const content = `===============================================================
                    PROMENTOR FINANCIAL STATEMENT
===============================================================
Date of Statement:   ${dateStr}
Currency:            ${e?.currency || 'USD'}

SUMMARY
---------------------------------------------------------------
Available Balance:   $${((e?.availableBalanceCents || 0) / 100).toFixed(2)}
Held in Escrow:      $${((e?.pendingEscrowCents || 0) / 100).toFixed(2)}
Lifetime Volume:     $${((e?.lifetimeEarningsCents || 0) / 100).toFixed(2)}
Completed Sessions:  ${e?.completedSessions || sessions.length}

SETTLED & RECENT TRANSACTIONS
---------------------------------------------------------------
${sessions.length > 0 ? sessions.map(s => `${s.date || 'Recent'} | ${(s.topic || 'Mentorship Session').padEnd(30)} | $${((s.priceCents || 0) / 100).toFixed(2).padStart(8)} | ${s.status.toUpperCase()}`).join('\n') : 'No recent transaction history recorded in current settlement period.'}

===============================================================
ProMentor Treasury Engine · Escrow Guaranteed
===============================================================`;

    const blob = new Blob([content], { type: 'text/plain;charset=utf-8' });
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `promentor-earnings-statement-${Date.now()}.txt`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    window.URL.revokeObjectURL(url);

    this.statementDownloaded.set(true);
    setTimeout(() => {
      this.statementDownloaded.set(false);
    }, 4000);
  }
}

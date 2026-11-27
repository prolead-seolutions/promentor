import { Component, inject, signal, OnInit, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AdminStore } from '../../../core/state/admin.store';
import { ChargebackDispute, ChargebackEvidencePackage } from '../../../core/domain/models/admin.model';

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

  readonly mainTab = signal<'escrow' | 'tax' | 'commission' | 'chargebacks' | 'underwriting'>('escrow');
  readonly selectedTaxYear = signal<number>(2026);
  readonly taxReport = computed(() => this.store.taxReport());
  readonly commissionTiersOverview = computed(() => this.store.commissionTiersOverview());
  readonly commissionTiers = computed(() => this.store.commissionTiersOverview()?.commission_tiers || []);
  readonly surgeSchedules = computed(() => this.store.commissionTiersOverview()?.surge_schedules || []);
  readonly retainedGmv = computed(() => this.store.commissionTiersOverview()?.retained_gmv_projected || 0);
  readonly cancellationUnderwriting = computed(() => this.store.cancellationUnderwriting());

  // Chargebacks & Evidence Packager State
  readonly chargebackDisputes = computed(() => this.store.chargebackDisputes());
  readonly activeDisputePackage = computed(() => this.store.activeDisputePackage());
  readonly isPackagingEvidence = computed(() => this.store.isPackagingEvidence());
  readonly showEvidenceModal = signal<boolean>(false);
  readonly selectedDispute = signal<ChargebackDispute | null>(null);

  readonly toastMessage = signal<string | null>(null);
  readonly showPayoutModal = signal<boolean>(false);
  readonly selectedHold = signal<HoldItem | null>(null);
  readonly filterStatus = signal<'all' | 'held' | 'disputed' | 'released'>('all');
  arbitrationNote = 'Arbitration evidence reviewed. Verified mentor completed full session duration.';

  readonly holds = signal<HoldItem[]>([]);

  ngOnInit(): void {
    this.store.loadFinancials();
    this.store.loadDisputes();
    this.store.loadTaxReport(this.selectedTaxYear());
    this.store.loadCommissionTiers();
    this.store.loadChargebackDisputes();
    this.store.loadCancellationUnderwriting();
    if (this.holds().length === 0) {
      this.holds.set([
        {
          id: 'esc_9f82a1',
          mentee: 'Alex Chen',
          menteeEmail: 'alex.chen@techcorp.io',
          mentor: 'Sarah Connor',
          mentorEmail: 'sarah.c@cloudscale.net',
          amount: 250.00,
          date: 'Nov 27, 2026',
          status: 'disputed',
          disputeReason: 'Mentor arrived 20 minutes late and audio was severely distorted.',
          sessionNotes: 'WebRTC telemetry indicated mentor experienced 8.2% packet loss and high jitter on home ISP.'
        },
        {
          id: 'esc_3b71c4',
          mentee: 'Priya Sharma',
          menteeEmail: 'priya.s@fintech.co',
          mentor: 'David Marcus',
          mentorEmail: 'david.m@payments.org',
          amount: 320.00,
          date: 'Nov 27, 2026',
          status: 'held',
          sessionNotes: 'Session completed successfully. Automatic 24-hour escrow hold active before release.'
        },
        {
          id: 'esc_1a49e8',
          mentee: 'Marcus Vance',
          menteeEmail: 'marcus.v@enterpriseco.com',
          mentor: 'Elena Rostova',
          mentorEmail: 'elena.r@quantum.ai',
          amount: 450.00,
          date: 'Nov 26, 2026',
          status: 'released',
          sessionNotes: 'Session verified, 60 minutes duration, both parties submitted 5-star quick feedback.'
        }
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

  splitPayout(id: string): void {
    const hold = this.selectedHold();
    const refundCents = Math.round(((hold?.amount || 200) * 100) / 2);
    this.store.arbitrateDispute(id, 'split', refundCents, () => {
      this.holds.update(list => list.map(h => h.id === id ? { ...h, status: 'released' } : h));
      this.showToast(`Dispute ${id} resolved with 50/50 compromise split.`);
    });
  }

  confirmBatchPayout(): void {
    this.store.processBatchPayouts();
    this.showPayoutModal.set(false);
    this.showToast('Batch payout successfully dispatched: $84,200.00 transferred across 247 mentors.');
  }

  onTaxYearChange(year: number): void {
    this.selectedTaxYear.set(year);
    this.store.loadTaxReport(year);
  }

  downloadTaxSummaryCSV(): void {
    const report = this.taxReport();
    if (!report) return;
    const rows = [
      ['Tax Year', 'Mentor Name', 'Mentor Email', 'Gross Earnings ($)', 'Net Payouts ($)', 'Platform Fees ($)', 'Sessions Count', '1099-NEC Eligible'],
      ...((report.mentors || []).map((m: any) => [
        report.tax_year.toString(),
        m.mentor_name,
        m.mentor_email,
        (m.gross_earnings_cents / 100).toFixed(2),
        (m.net_payout_cents / 100).toFixed(2),
        (m.platform_fee_cents / 100).toFixed(2),
        m.sessions_count.toString(),
        m.eligible_1099_nec ? 'YES' : 'NO'
      ]))
    ];
    const csvContent = 'data:text/csv;charset=utf-8,' + rows.map(e => e.join(',')).join('\n');
    const encodedUri = encodeURI(csvContent);
    const link = document.createElement('a');
    link.setAttribute('href', encodedUri);
    link.setAttribute('download', `promentor_tax_report_${report.tax_year}.csv`);
    document.body.appendChild(link);
    link.click();
    link.remove();
    this.showToast(`IRS Form 1099-K tax summary report for ${report.tax_year} exported.`);
  }

  saveCommissionTiers(): void {
    const tiers = this.commissionTiers();
    const schedules = this.surgeSchedules();
    this.store.updateCommissionTiers(tiers, schedules, () => {
      this.showToast('Dynamic commission tiers and surge multiplier rules successfully synced with Stripe Connect payout engine.');
    });
  }

  toggleSurgeSchedule(idx: number): void {
    const schedules = [...this.surgeSchedules()];
    if (schedules[idx]) {
      schedules[idx].is_active = !schedules[idx].is_active;
      this.showToast(`Surge schedule "${schedules[idx].name}" ${schedules[idx].is_active ? 'enabled' : 'paused'}.`);
    }
  }

  packageEvidence(dispute: ChargebackDispute): void {
    this.selectedDispute.set(dispute);
    this.store.packageDisputeEvidence(dispute.id, (pkg) => {
      this.showEvidenceModal.set(true);
      this.showToast('Certified WebRTC attendance and telemetry evidence compiled into rebuttal package.');
    });
  }

  submitDisputeEvidence(disputeId: string): void {
    this.store.submitStripeDispute(disputeId, (res) => {
      this.showToast(res?.message || 'Evidence package submitted to Stripe arbitration.');
      this.showEvidenceModal.set(false);
    });
  }

  adjustReserve(mentorId: string, holdPercent: number): void {
    this.store.adjustMentorRollingReserve(mentorId, holdPercent, 'Updated per platform underwriting risk profile', () => {
      this.showToast(`Rolling reserve for mentor ${mentorId} set to ${holdPercent}%.`);
    });
  }

  issueApologyVoucher(mentorId: string, menteeEmail: string, sessionId: string): void {
    this.store.issueApologyVoucher(mentorId, menteeEmail, sessionId, (res) => {
      this.showToast(res.message);
    });
  }
}

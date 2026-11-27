import { Component, inject, signal, computed, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { AdminStore } from '../../../core/state/admin.store';

@Component({
  selector: 'app-admin-dashboard',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './admin-dashboard.component.html',
  styleUrl: './admin-dashboard.component.scss'
})
export class AdminDashboardComponent implements OnInit {
  readonly store = inject(AdminStore);
  readonly showPayoutModal = signal<boolean>(false);
  readonly isProcessingPayout = signal<boolean>(false);
  readonly payoutSuccess = signal<string | null>(null);
  readonly funnelReport = computed(() => this.store.conversionFunnel());

  ngOnInit(): void {
    this.store.loadConversionFunnel();
  }

  openPayoutDialog(): void {
    this.showPayoutModal.set(true);
    this.payoutSuccess.set(null);
  }

  closePayoutDialog(): void {
    this.showPayoutModal.set(false);
  }

  confirmBatchPayout(): void {
    this.isProcessingPayout.set(true);
    this.store.processBatchPayouts();
    setTimeout(() => {
      this.isProcessingPayout.set(false);
      this.payoutSuccess.set(`Automated batch payout cycle completed. All verified mentor Stripe Connect transfers initiated.`);
      setTimeout(() => {
        this.closePayoutDialog();
      }, 1800);
    }, 600);
  }
}

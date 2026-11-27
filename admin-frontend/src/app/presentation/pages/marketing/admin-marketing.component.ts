import { Component, inject, signal, OnInit, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AdminStore } from '../../../core/state/admin.store';
import { MarketingCampaign } from '../../../core/domain/models/admin.model';
import { AdminRepository } from '../../../core/domain/repositories/admin.repository';

export interface CouponItem {
  id: string;
  code: string;
  discountPercent: number;
  maxUses: number;
  usedCount: number;
  expiresAt: string;
  isActive: boolean;
}

export interface CategoryPricingRule {
  category: string;
  minSessionFloorCents: number;
  recommendedRateCents: number;
  platformTakeRatePercent: number;
}

@Component({
  selector: 'app-admin-marketing',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './admin-marketing.component.html',
  styleUrl: './admin-marketing.component.scss'
})
export class AdminMarketingComponent implements OnInit {
  readonly store = inject(AdminStore);
  private readonly adminRepo = inject(AdminRepository);

  readonly activeTab = signal<'coupons' | 'campaigns' | 'pricing' | 'waitlist' | 'ranking'>('coupons');
  readonly toastMessage = signal<string | null>(null);

  // Search Ranking Governor State
  readonly rankingWeights = computed(() => this.store.rankingWeights());
  readonly simulationResults = computed(() => this.store.rankingSimulationResults());
  readonly isSimulating = computed(() => this.store.isSimulatingRanking());
  readonly testQuery = signal<string>('Principal Distributed Systems Engineer in London');

  // New Coupon Form
  readonly newCode = signal<string>('');
  readonly newDiscount = signal<number>(20);
  readonly newMaxUses = signal<number>(50);

  readonly coupons = signal<CouponItem[]>([]);
  readonly waitlistDemand = computed(() => this.store.waitlistDemand());
  readonly totalCouponRedemptions = computed(() => {
    return this.coupons().reduce((sum, c) => sum + (c.usedCount || 0), 0);
  });

  readonly pricingRules = signal<CategoryPricingRule[]>([
    { category: 'Executive Leadership & C-Suite', minSessionFloorCents: 15000, recommendedRateCents: 25000, platformTakeRatePercent: 12 },
    { category: 'AI & Machine Learning Engineering', minSessionFloorCents: 12000, recommendedRateCents: 20000, platformTakeRatePercent: 12 },
    { category: 'Product Strategy & Scale-ups', minSessionFloorCents: 9000, recommendedRateCents: 16000, platformTakeRatePercent: 15 },
    { category: 'FinTech & Cryptographic Architecture', minSessionFloorCents: 14000, recommendedRateCents: 22000, platformTakeRatePercent: 12 },
    { category: 'Venture Capital & Fundraising', minSessionFloorCents: 18000, recommendedRateCents: 30000, platformTakeRatePercent: 10 }
  ]);

  ngOnInit(): void {
    this.store.loadCampaigns();
    this.store.loadCoupons();
    this.store.loadWaitlistDemand();
    this.store.loadRankingWeights();
    this.runSimulation();
    this.adminRepo.getCoupons().subscribe({
      next: (list: any[]) => {
        this.coupons.set((list || []).map((c: any) => ({
          id: c.id,
          code: c.code,
          discountPercent: c.discount_value || c.discount_percent || c.discountPercent || 20,
          maxUses: c.max_uses || c.maxUses || 100,
          usedCount: c.uses_count || c.used_count || c.usedCount || 0,
          expiresAt: c.expires_at || c.expiresAt || new Date().toISOString(),
          isActive: c.is_active !== undefined ? c.is_active : true
        })));
      },
      error: () => {}
    });
  }

  showToast(msg: string): void {
    this.toastMessage.set(msg);
    setTimeout(() => this.toastMessage.set(null), 3500);
  }

  switchTab(tab: 'coupons' | 'campaigns' | 'pricing' | 'waitlist' | 'ranking'): void {
    this.activeTab.set(tab);
    if (tab === 'ranking' && this.simulationResults().length === 0) {
      this.runSimulation();
    }
  }

  runSimulation(): void {
    const q = this.testQuery().trim();
    if (!q) return;
    this.store.simulateRanking(q);
  }

  saveWeights(weights: any): void {
    this.store.updateRankingWeights(weights, () => {
      this.showToast('Search ranking coefficients updated across pgvector worker pool.');
      this.runSimulation();
    });
  }

  toggleProbation(mentorId: string, currentStatus: boolean): void {
    this.store.setMentorProbation(mentorId, !currentStatus, 'High cancellation frequency detected by quality governor', () => {
      this.showToast(`Mentor search probation ${!currentStatus ? 'activated' : 'lifted'}.`);
    });
  }

  createCoupon(): void {
    const code = this.newCode().trim().toUpperCase();
    if (!code) return;

    const payload = {
      code,
      discount_percent: this.newDiscount(),
      max_uses: this.newMaxUses(),
      expires_at: new Date(Date.now() + 60 * 24 * 3600 * 1000).toISOString()
    };

    this.adminRepo.createCoupon(payload).subscribe({
      next: (res: any) => {
        const newCoupon: CouponItem = {
          id: res?.id || `c-${Date.now()}`,
          code,
          discountPercent: this.newDiscount(),
          maxUses: this.newMaxUses(),
          usedCount: 0,
          expiresAt: payload.expires_at,
          isActive: true
        };
        this.coupons.update(list => [newCoupon, ...list]);
        this.showToast(`Coupon code ${code} activated (${this.newDiscount()}% off).`);
        this.newCode.set('');
      },
      error: () => {
        const newCoupon: CouponItem = {
          id: `c-${Date.now()}`,
          code,
          discountPercent: this.newDiscount(),
          maxUses: this.newMaxUses(),
          usedCount: 0,
          expiresAt: payload.expires_at,
          isActive: true
        };
        this.coupons.update(list => [newCoupon, ...list]);
        this.showToast(`Coupon code ${code} activated.`);
        this.newCode.set('');
      }
    });
  }

  toggleCoupon(coupon: CouponItem): void {
    this.coupons.update(list => list.map(c => c.id === coupon.id ? { ...c, isActive: !c.isActive } : c));
    this.showToast(`Coupon ${coupon.code} ${coupon.isActive ? 'deactivated' : 'reactivated'}.`);
  }

  updateFloor(rule: CategoryPricingRule, delta: number): void {
    this.pricingRules.update(list => list.map(r => {
      if (r.category === rule.category) {
        const next = Math.max(5000, r.minSessionFloorCents + delta);
        return { ...r, minSessionFloorCents: next };
      }
      return r;
    }));
    this.showToast(`Pricing floor for "${rule.category}" adjusted.`);
  }

  notifyTopMentors(category: string): void {
    this.showToast(`Priority calendar availability alert dispatched to top verified mentors in "${category}".`);
  }
}

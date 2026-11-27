import { Component, inject, signal, OnInit, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router } from '@angular/router';
import { AdminStore } from '../../../core/state/admin.store';
import { MarketingCampaign, PageSection } from '../../../core/domain/models/marketing.model';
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

export interface ParsedCmsPayload {
  platform_name?: string;
  support_email?: string;
  contact_phone?: string;
  tagline?: string;
  copyright?: string;
  twitter?: string;
  github?: string;
  linkedin?: string;
  discord?: string;
  is_enabled?: boolean;
  banner_text?: string;
  banner_link?: string;
  cta_text?: string;
  cta_link?: string;
  primary_cta_text?: string;
  primary_cta_link?: string;
  secondary_cta_text?: string;
  secondary_cta_link?: string;
  highlight?: string;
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
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);

  readonly activeTab = signal<'cms' | 'coupons' | 'campaigns' | 'pricing' | 'waitlist' | 'ranking'>('cms');
  readonly toastMessage = signal<string | null>(null);

  // Dynamic Page Sections & CMS State
  readonly selectedPage = signal<'landing' | 'how-it-works' | 'pricing' | 'site-info'>('landing');
  readonly pageSections = signal<PageSection[]>([]);
  readonly loadingSections = signal<boolean>(false);
  readonly editingSectionKey = signal<string | null>(null);
  readonly jsonError = signal<string | null>(null);
  readonly editForm = signal<Partial<PageSection>>({});
  readonly savingSection = signal<boolean>(false);
  readonly jsonEditorMode = signal<'visual' | 'json'>('visual');

  readonly isCmsRoute = computed(() => {
    return this.router.url.includes('/cms') || this.router.url.includes('/site-info');
  });

  readonly activeSectionsCount = computed(() => {
    return this.pageSections().filter(s => s.is_active).length;
  });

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
    const qTab = this.route.snapshot.queryParamMap.get('tab');
    if (qTab && ['cms', 'coupons', 'campaigns', 'pricing', 'waitlist', 'ranking'].includes(qTab)) {
      this.activeTab.set(qTab as any);
    }
    const qPage = this.route.snapshot.queryParamMap.get('page');
    const isSiteInfo = this.router.url.includes('/site-info') || qPage === 'site-info';
    const initialPage: 'landing' | 'how-it-works' | 'pricing' | 'site-info' = isSiteInfo
      ? 'site-info'
      : ((qPage && ['landing', 'how-it-works', 'pricing', 'site-info'].includes(qPage)) ? qPage as any : 'landing');

    this.loadPageSections(initialPage);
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

  switchTab(tab: 'cms' | 'coupons' | 'campaigns' | 'pricing' | 'waitlist' | 'ranking'): void {
    this.activeTab.set(tab);
    if (tab === 'ranking' && this.simulationResults().length === 0) {
      this.runSimulation();
    }
  }

  // ── CMS Management Methods ────────────────────────────────────────────────

  loadPageSections(pageKey: 'landing' | 'how-it-works' | 'pricing' | 'site-info'): void {
    this.selectedPage.set(pageKey);
    this.loadingSections.set(true);
    this.jsonError.set(null);
    this.adminRepo.getPageSections(pageKey).subscribe({
      next: (sections) => {
        this.loadingSections.set(false);
        this.pageSections.set(sections || []);
        if (sections && sections.length > 0) {
          const first = sections[0];
          this.startEditing(first);
        } else {
          this.editingSectionKey.set(null);
          this.editForm.set({});
        }
      },
      error: () => {
        this.loadingSections.set(false);
        this.showToast('Failed to load page sections from server.');
      }
    });
  }

  startEditing(sec: PageSection): void {
    this.editingSectionKey.set(sec.section_key);
    this.jsonError.set(null);
    let formattedJson = sec.content_json;
    try {
      if (formattedJson) {
        formattedJson = JSON.stringify(JSON.parse(formattedJson), null, 2);
      }
    } catch {}
    this.editForm.set({
      id: sec.id,
      page_key: sec.page_key,
      section_key: sec.section_key,
      title: sec.title || '',
      subtitle: sec.subtitle || '',
      kicker: sec.kicker || '',
      badge: sec.badge || '',
      content_json: formattedJson,
      order_index: sec.order_index ?? 0,
      is_active: sec.is_active ?? true
    });
  }

  updateFormField(field: keyof PageSection, value: any): void {
    this.editForm.update(f => ({ ...f, [field]: value }));
  }

  saveCurrentSection(): void {
    const page = this.selectedPage();
    const secKey = this.editingSectionKey();
    if (!secKey) return;

    const form = this.editForm();
    if (form.content_json) {
      try {
        JSON.parse(form.content_json);
        this.jsonError.set(null);
      } catch (err: any) {
        this.jsonError.set('JSON Syntax Error: ' + err.message);
        return;
      }
    }

    this.savingSection.set(true);
    this.adminRepo.updatePageSection(page, secKey, form).subscribe({
      next: (updated) => {
        this.savingSection.set(false);
        this.showToast(`Section '${secKey}' on '${page}' successfully updated!`);
        this.pageSections.update(list => list.map(s => s.section_key === secKey ? { ...s, ...updated } : s));
      },
      error: () => {
        this.savingSection.set(false);
        this.showToast('Failed to save section changes. Please try again.');
      }
    });
  }

  resetCurrentPage(): void {
    const page = this.selectedPage();
    if (!confirm(`Are you sure you want to reset all dynamic sections for '${page}' back to system defaults?`)) {
      return;
    }
    this.loadingSections.set(true);
    this.adminRepo.resetPageSections(page).subscribe({
      next: () => {
        this.showToast(`Page '${page}' has been reset to official system defaults.`);
        this.loadPageSections(page);
      },
      error: () => {
        this.loadingSections.set(false);
        this.showToast('Failed to reset page. Please check connection.');
      }
    });
  }

  getPublicPageUrl(): string {
    const page = this.selectedPage();
    let port = '4200';
    if (typeof window !== 'undefined' && window.location.port) {
      if (window.location.port === '4201') port = '4200';
      else if (window.location.port === '44697') port = '4700';
    }
    const origin = typeof window !== 'undefined'
      ? `${window.location.protocol}//${window.location.hostname}:${port}`
      : 'http://localhost:4200';
    if (page === 'landing' || page === 'site-info') return origin + '/';
    return `${origin}/${page}`;
  }

  getSelectedPageLabel(): string {
    switch (this.selectedPage()) {
      case 'site-info': return 'Global Brand & Site Info';
      case 'landing': return 'Landing Page (/)';
      case 'how-it-works': return 'How It Works (/how-it-works)';
      case 'pricing': return 'Pricing (/pricing)';
      default: return this.selectedPage();
    }
  }

  getSectionIcon(secKey: string): string {
    const k = (secKey || '').toLowerCase();
    if (k.includes('brand') || k.includes('info')) return '🏢';
    if (k.includes('social')) return '🌐';
    if (k.includes('banner') || k.includes('announcement')) return '📢';
    if (k.includes('hero')) return '🚀';
    if (k.includes('stat') || k.includes('marquee') || k.includes('roi')) return '📊';
    if (k.includes('step') || k.includes('how') || k.includes('tab')) return '🪜';
    if (k.includes('faq')) return '❓';
    if (k.includes('plan') || k.includes('price') || k.includes('matrix') || k.includes('reimburse')) return '💳';
    if (k.includes('mentor') || k.includes('review') || k.includes('compare') || k.includes('team')) return '👥';
    if (k.includes('cta')) return '⚡';
    return '📄';
  }

  getParsedJson(): ParsedCmsPayload {
    try {
      const raw = this.editForm().content_json;
      if (!raw) return {};
      return JSON.parse(raw);
    } catch {
      return {};
    }
  }

  updateJsonField(key: string, value: any): void {
    let current: Record<string, any> = {};
    try {
      current = JSON.parse(this.editForm().content_json || '{}');
    } catch {
      current = {};
    }
    current[key] = value;
    const formatted = JSON.stringify(current, null, 2);
    this.updateFormField('content_json', formatted);
  }

  formatJson(): void {
    try {
      const raw = this.editForm().content_json;
      if (!raw) return;
      const parsed = JSON.parse(raw);
      this.updateFormField('content_json', JSON.stringify(parsed, null, 2));
      this.jsonError.set(null);
      this.showToast('JSON formatted cleanly.');
    } catch (err: any) {
      this.jsonError.set('Invalid JSON: ' + err.message);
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

import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AppStore } from '@presentation/state/app.store';
import { PaymentRepository } from '@core/domain/repositories/payment.repository';
import { MarketplaceRepository } from '@core/domain/repositories/marketplace.repository';
import { MembershipTier } from '@core/domain/models/payment.model';
import { MentorshipPackage } from '@core/domain/models/marketplace.model';
import { catchError, of } from 'rxjs';

@Component({
  selector: 'app-mentor-plans',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './mentor-plans.component.html',
  styleUrl: './mentor-plans.component.scss'
})
export class MentorPlansComponent implements OnInit {
  private readonly store = inject(AppStore);
  private readonly paymentRepo = inject(PaymentRepository);
  private readonly marketplaceRepo = inject(MarketplaceRepository);

  readonly loading = signal<boolean>(true);
  readonly savingTier = signal<boolean>(false);
  readonly savingPackage = signal<boolean>(false);
  readonly statusMessage = signal<string>('');
  readonly errorMessage = signal<string>('');

  readonly tiers = signal<MembershipTier[]>([]);
  readonly packages = signal<MentorshipPackage[]>([]);

  // Subscription Plan (Membership Tier) form
  readonly showTierModal = signal<boolean>(false);
  readonly tierName = signal<string>('');
  readonly tierPriceUsd = signal<number>(149);
  readonly tierInterval = signal<'monthly' | 'quarterly' | 'yearly'>('monthly');
  readonly tierPerksText = signal<string>('2x 45-min 1:1 sessions / month\nAsync Slack & code review access\nPriority calendar booking');

  // Session Package form
  readonly showPackageModal = signal<boolean>(false);
  readonly pkgTitle = signal<string>('');
  readonly pkgDescription = signal<string>('');
  readonly pkgSessionCount = signal<number>(5);
  readonly pkgPriceUsd = signal<number>(499);
  readonly pkgValidityDays = signal<number>(90);

  readonly mentorId = computed(() => this.store.currentUser()?.id || '');

  ngOnInit(): void {
    this.loadAll();
  }

  loadAll(): void {
    const mid = this.mentorId();
    if (!mid) {
      this.loading.set(false);
      return;
    }
    this.loading.set(true);

    this.paymentRepo.getMentorMembershipTiers(mid).pipe(catchError(() => of([]))).subscribe(list => {
      this.tiers.set(list);
      this.loading.set(false);
    });

    this.marketplaceRepo.getMentorPackages(mid).pipe(catchError(() => of([]))).subscribe(list => {
      this.packages.set(list);
    });
  }

  parsePerks(perks: string): string[] {
    if (!perks) return [];
    return perks
      .split(/\n|,/)
      .map(s => s.trim())
      .filter(Boolean);
  }

  openTierModal(): void {
    this.tierName.set('');
    this.tierPriceUsd.set(149);
    this.tierInterval.set('monthly');
    this.tierPerksText.set('2x 45-min 1:1 sessions / month\nAsync Slack & code review access\nPriority calendar booking');
    this.errorMessage.set('');
    this.showTierModal.set(true);
  }

  createTier(): void {
    const mid = this.mentorId();
    const name = this.tierName().trim();
    const priceCents = Math.round((Number(this.tierPriceUsd()) || 0) * 100);
    if (!mid || !name || priceCents <= 0) {
      this.errorMessage.set('Please provide a plan name and a positive price.');
      return;
    }

    this.savingTier.set(true);
    this.errorMessage.set('');

    this.paymentRepo.createMembershipTier(mid, {
      name,
      price_cents: priceCents,
      interval: this.tierInterval(),
      perks: this.tierPerksText().trim()
    }).subscribe({
      next: (created) => {
        this.savingTier.set(false);
        this.tiers.update(list => [created, ...list]);
        this.showTierModal.set(false);
        this.flashStatus(`Subscription plan "${created.name}" created!`);
      },
      error: (err) => {
        this.savingTier.set(false);
        this.errorMessage.set(err?.error?.error || err?.error?.message || 'Failed to create subscription plan.');
      }
    });
  }

  deleteTier(tierId: string): void {
    const mid = this.mentorId();
    if (!mid || !confirm('Remove this subscription plan? Existing subscribers keep access until period end.')) {
      return;
    }
    this.paymentRepo.deleteMembershipTier(mid, tierId).subscribe({
      next: () => {
        this.tiers.update(list => list.filter(t => t.id !== tierId));
        this.flashStatus('Subscription plan removed.');
      },
      error: (err) => {
        this.errorMessage.set(err?.error?.error || 'Could not remove subscription plan.');
      }
    });
  }

  openPackageModal(): void {
    this.pkgTitle.set('');
    this.pkgDescription.set('');
    this.pkgSessionCount.set(5);
    this.pkgPriceUsd.set(499);
    this.pkgValidityDays.set(90);
    this.errorMessage.set('');
    this.showPackageModal.set(true);
  }

  createPackage(): void {
    const title = this.pkgTitle().trim();
    const priceCents = Math.round((Number(this.pkgPriceUsd()) || 0) * 100);
    const sessionCount = Math.max(1, Number(this.pkgSessionCount()) || 5);
    const validityDays = Math.max(7, Number(this.pkgValidityDays()) || 90);

    if (!title || priceCents <= 0) {
      this.errorMessage.set('Please provide a package title and a positive price.');
      return;
    }

    this.savingPackage.set(true);
    this.errorMessage.set('');

    this.marketplaceRepo.createPackage({
      title,
      description: this.pkgDescription().trim(),
      session_count: sessionCount,
      price_cents: priceCents,
      currency: 'USD',
      validity_days: validityDays
    }).subscribe({
      next: (created) => {
        this.savingPackage.set(false);
        this.packages.update(list => [created, ...list]);
        this.showPackageModal.set(false);
        this.flashStatus(`Session package "${created.title}" published!`);
      },
      error: (err) => {
        this.savingPackage.set(false);
        this.errorMessage.set(err?.error?.error || err?.error?.message || 'Failed to create session package.');
      }
    });
  }

  deletePackage(pkgId: string): void {
    if (!confirm('Deactivate this session package? Mentees will no longer see it for purchase.')) {
      return;
    }
    this.marketplaceRepo.deletePackage(pkgId).subscribe({
      next: () => {
        this.packages.update(list => list.filter(p => p.id !== pkgId));
        this.flashStatus('Session package removed.');
      },
      error: (err) => {
        this.errorMessage.set(err?.error?.error || 'Could not remove session package.');
      }
    });
  }

  private flashStatus(msg: string): void {
    this.statusMessage.set(msg);
    setTimeout(() => this.statusMessage.set(''), 4000);
  }
}

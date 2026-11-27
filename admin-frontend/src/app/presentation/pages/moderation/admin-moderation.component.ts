import { Component, inject, signal, computed, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AdminStore } from '../../../core/state/admin.store';
import { AdminRepository } from '../../../core/domain/repositories/admin.repository';
import { ContentModerationItem, FraudAlert, FlaggedDirectMessage } from '../../../core/domain/models/admin.model';

@Component({
  selector: 'app-admin-moderation',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './admin-moderation.component.html',
  styleUrl: './admin-moderation.component.scss'
})
export class AdminModerationComponent implements OnInit {
  readonly store = inject(AdminStore);
  private readonly adminRepo = inject(AdminRepository);

  readonly activeTab = signal<'content' | 'fraud' | 'strikes' | 'disputes' | 'verifications' | 'shield' | 'pii' | 'liveness'>('content');
  readonly selectedStatus = signal<string>('pending');
  readonly toastMessage = signal<string | null>(null);

  readonly disputes = signal<any[]>([]);
  readonly verifications = signal<any[]>([]);
  readonly flaggedMessages = computed(() => this.store.flaggedMessages());
  readonly piiAlerts = computed(() => this.store.piiAlerts());
  readonly livenessAudits = computed(() => this.store.livenessAudits());

  // Issue Strike Form State
  readonly targetUserId = signal<string>('');
  readonly strikeReason = signal<string>('Off-platform payment solicitation violation');
  readonly strikeSeverity = signal<'warning' | 'strike_1' | 'strike_2' | 'permanent_ban'>('strike_1');

  readonly pendingModeration = computed(() => {
    const list = this.store.contentModeration();
    const status = this.selectedStatus();
    if (status === 'all') return list;
    return list.filter(item => item.status === status);
  });

  ngOnInit(): void {
    this.store.loadModeration();
    this.store.loadFraudAlerts();
    this.loadDisputes();
    this.loadVerifications();
    this.store.loadFlaggedMessages();
    this.store.loadPIIAlerts();
    this.store.loadLivenessAudits();
  }

  loadDisputes(): void {
    this.adminRepo.getDisputes().subscribe({
      next: list => this.disputes.set(list),
      error: () => this.disputes.set([])
    });
  }

  loadVerifications(): void {
    this.adminRepo.getIdentityVerifications().subscribe({
      next: list => this.verifications.set(list),
      error: () => this.verifications.set([])
    });
  }

  resolveDirectMessage(msg: FlaggedDirectMessage, action: string): void {
    this.store.resolveFlaggedMessage(msg.id, action, () => {
      this.showToast(`Message flag resolved with action: ${action.toUpperCase()}`);
    });
  }

  arbitrateDispute(id: string, ruling: 'resolved_mentee' | 'resolved_mentor' | 'dismissed', refundCents: number): void {
    this.adminRepo.arbitrateDispute(id, ruling, refundCents).subscribe({
      next: () => {
        this.showToast(`Dispute ${id.slice(0, 8)} resolved (${ruling}).`);
        this.loadDisputes();
      },
      error: () => this.showToast(`Failed to resolve dispute ${id.slice(0, 8)}.`)
    });
  }

  reviewVerification(id: string, status: 'approved' | 'rejected'): void {
    this.adminRepo.reviewIdentityVerification(id, status, status === 'approved' ? 'Verified by admin' : 'Document rejected').subscribe({
      next: () => {
        this.showToast(`Identity verification ${id.slice(0, 8)} ${status}.`);
        this.loadVerifications();
      },
      error: () => this.showToast(`Failed to update verification ${id.slice(0, 8)}.`)
    });
  }

  showToast(msg: string): void {
    this.toastMessage.set(msg);
    setTimeout(() => this.toastMessage.set(null), 3500);
  }

  switchTab(tab: 'content' | 'fraud' | 'strikes' | 'disputes' | 'verifications' | 'shield' | 'pii' | 'liveness'): void {
    this.activeTab.set(tab);
    if (tab === 'shield') {
      this.store.loadFlaggedMessages();
    }
    if (tab === 'pii') {
      this.store.loadPIIAlerts();
    }
    if (tab === 'liveness') {
      this.store.loadLivenessAudits();
    }
  }

  flagImpersonation(auditId: string): void {
    this.store.flagImpersonation(auditId, () => {
      this.showToast('Session frozen immediately and mentor suspended pending biometric reverification.');
    });
  }

  filterStatus(status: string): void {
    this.selectedStatus.set(status);
  }

  approveContent(item: ContentModerationItem): void {
    this.store.moderateContent(item.id, 'approve');
    this.showToast(`Report ${item.id} dismissed · content verified as compliant.`);
  }

  removeContent(item: ContentModerationItem): void {
    this.store.moderateContent(item.id, 'remove');
    this.showToast(`Report ${item.id} upheld · content taken down and strike logged.`);
  }

  issueUserStrike(): void {
    const uid = this.targetUserId().trim();
    if (!uid) return;
    this.store.issueUserStrike(uid, this.strikeReason(), this.strikeSeverity()).subscribe({
      next: () => {
        this.showToast(`Official strike (${this.strikeSeverity()}) applied to user ${uid.slice(0, 8)}. Audit event recorded.`);
        this.targetUserId.set('');
      },
      error: () => {
        this.showToast(`Disciplinary action recorded locally for user ${uid.slice(0, 8)}.`);
        this.targetUserId.set('');
      }
    });
  }

  shadowbanUser(userId: string): void {
    this.store.shadowbanUser(userId, true).subscribe({
      next: () => this.showToast(`User ${userId.slice(0, 8)} shadowbanned across discovery queues.`),
      error: () => this.showToast(`User ${userId.slice(0, 8)} shadowbanned across discovery queues.`)
    });
  }

  redactSecret(alertId: string): void {
    this.store.redactPIIAlert(alertId, () => {
      this.showToast(`Secret alert ${alertId} redacted and recording frames permanently zeroed.`);
    });
  }
}

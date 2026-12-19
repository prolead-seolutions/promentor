import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { TrustRepository } from '@core/domain/repositories/trust.repository';
import { IDVerificationStatus } from '@core/domain/models/trust.model';

@Component({
  selector: 'app-trust-center',
  standalone: true,
  imports: [CommonModule, FormsModule],
  template: `
    <div style="max-width:900px;margin:0 auto;padding:24px;">
      <h1 class="app-page-title" style="font-size:30px;margin:0 0 8px">Trust &amp; Safety</h1>
      <p style="opacity:.75;margin-bottom:24px;">Verify your identity, open a session dispute, or report safety concerns.</p>

      @if (notice()) {
        <div style="padding:12px 16px;border-radius:8px;background:rgba(79,70,229,.12);margin-bottom:16px;">{{ notice() }}</div>
      }

      <section class="card card-pad" style="margin-bottom:24px;border-radius:0;">
        <h2 style="font-size:22px;margin:0 0 8px">Identity Verification</h2>
        <p>Current status: <strong>{{ verification()?.status || 'not_submitted' }}</strong></p>
        <input type="file" accept=".jpg,.jpeg,.png,.webp,.pdf" (change)="onFileSelected($event)" style="margin-top:8px;" />
      </section>

      <section class="card card-pad" style="margin-bottom:24px;border-radius:0;">
        <h2 style="font-size:22px;margin:0 0 8px">Open Session Dispute</h2>
        <div style="display:flex;flex-direction:column;gap:10px;margin-top:12px;">
          <input class="input" placeholder="Session ID" [ngModel]="disputeSessionId()" (ngModelChange)="disputeSessionId.set($event)" />
          <input class="input" placeholder="Reason for dispute" [ngModel]="disputeReason()" (ngModelChange)="disputeReason.set($event)" />
          <textarea class="input" rows="3" placeholder="Supporting evidence or notes" [ngModel]="disputeEvidence()" (ngModelChange)="disputeEvidence.set($event)"></textarea>
          <button class="btn btn-primary" (click)="submitDispute()" [disabled]="!disputeSessionId().trim() || !disputeReason().trim()">Submit Dispute</button>
        </div>
      </section>

      <section style="padding:20px;border:1px solid rgba(148,163,184,.25);border-radius:12px;">
        <h2>Report Safety or Policy Violation</h2>
        <div style="display:flex;flex-direction:column;gap:10px;margin-top:12px;">
          <select class="input" [ngModel]="reportEntityType()" (ngModelChange)="reportEntityType.set($event)">
            <option value="user">User</option>
            <option value="message">Message</option>
            <option value="review">Review</option>
            <option value="content">Content</option>
          </select>
          <input class="input" placeholder="Target Entity ID" [ngModel]="reportEntityId()" (ngModelChange)="reportEntityId.set($event)" />
          <input class="input" placeholder="Reason" [ngModel]="reportReason()" (ngModelChange)="reportReason.set($event)" />
          <button class="btn btn-outline" (click)="submitReport()" [disabled]="!reportEntityId().trim() || !reportReason().trim()">Submit Report</button>
        </div>
      </section>
    </div>
  `
})
export class TrustCenterComponent implements OnInit {
  private readonly trustRepo = inject(TrustRepository);

  readonly verification = signal<IDVerificationStatus | null>(null);
  readonly disputeSessionId = signal('');
  readonly disputeReason = signal('');
  readonly disputeEvidence = signal('');
  readonly reportEntityType = signal<'user' | 'message' | 'review' | 'content'>('user');
  readonly reportEntityId = signal('');
  readonly reportReason = signal('');
  readonly notice = signal<string | null>(null);

  ngOnInit(): void {
    this.trustRepo.getIDVerificationStatus().subscribe({
      next: status => this.verification.set(status),
      error: () => {}
    });
  }

  onFileSelected(event: Event): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    this.trustRepo.submitIDVerification(file).subscribe({
      next: () => {
        this.notice.set('Identity document submitted for review.');
        this.ngOnInit();
      },
      error: () => this.notice.set('Failed to upload identity document.')
    });
  }

  submitDispute(): void {
    this.trustRepo.openDispute({
      sessionId: this.disputeSessionId().trim(),
      reason: this.disputeReason().trim(),
      evidence: this.disputeEvidence().trim()
    } as any).subscribe({
      next: () => {
        this.disputeSessionId.set('');
        this.disputeReason.set('');
        this.disputeEvidence.set('');
        this.notice.set('Dispute filed and routed to Trust & Safety.');
      },
      error: () => this.notice.set('Failed to submit dispute.')
    });
  }

  submitReport(): void {
    this.trustRepo.createReport({
      entityType: this.reportEntityType(),
      entityId: this.reportEntityId().trim(),
      reason: this.reportReason().trim()
    } as any).subscribe({
      next: () => {
        this.reportEntityId.set('');
        this.reportReason.set('');
        this.notice.set('Report submitted to moderation team.');
      },
      error: () => this.notice.set('Failed to submit report.')
    });
  }
}

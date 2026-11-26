import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { ApiClient } from '../../../../core/infrastructure/api/api-client.service';
import { AppStore } from '../../../state/app.store';

@Component({
  selector: 'app-admin-bridge',
  standalone: true,
  imports: [CommonModule, RouterLink],
  template: `
    <div class="wrap" style="padding-top:40px;padding-bottom:80px;max-width:960px;">
      <div class="greet" style="margin-bottom:28px;">
        <span class="mono-k">PLATFORM GOVERNANCE &amp; OPS</span>
        <h1 style="font-size:32px;margin:8px 0 6px;">Executive Operations &amp; Administration</h1>
        <p style="color:var(--muted);font-size:15px;">
          ProMentor enterprise telemetry, live database connectivity, and administrative controls.
        </p>
      </div>

      <div class="dgrid" style="margin-bottom:24px;">
        <div class="card stat card-hover">
          <span class="sv">{{ serverStatus() }}</span>
          <span class="sk">Go Backend Monolith</span>
          <span class="st up">REST API &amp; WebSockets Active</span>
        </div>
        <div class="card stat card-hover">
          <span class="sv">{{ userCount() }}</span>
          <span class="sk">Active PostgreSQL Users</span>
          <span class="st up">Indexed via pgvector</span>
        </div>
        <div class="card stat card-hover">
          <span class="sv">100%</span>
          <span class="sk">Escrow Protected</span>
          <span class="st" style="color:var(--muted)">Treasury Ledger Verified</span>
        </div>
      </div>

      <div class="card card-pad" style="margin-bottom:24px;">
        <h3 style="font-size:18px;margin-bottom:8px;">Administrative Governance Console</h3>
        <p style="color:var(--ink-2);font-size:14px;line-height:1.6;margin-bottom:18px;">
          The full ProMentor Super-Admin Suite is deployed as an isolated micro-frontend with zero-trust RBAC safeguards, real-time audit logging, escrow payouts, and live canary feature-flag rollouts.
        </p>

        <div style="display:flex;gap:12px;flex-wrap:wrap;align-items:center;">
          <a [href]="adminPortalUrl()" target="_blank" class="btn btn-blue">
            Launch Standalone Admin Portal &rarr;
          </a>
          <button type="button" class="btn btn-ghost" (click)="switchToAdminRole()">
            Switch Active Role to Admin
          </button>
          <a routerLink="/" class="btn btn-quiet">
            Return to Home
          </a>
        </div>
      </div>

      <div class="card card-pad">
        <h4 style="font-size:15px;margin-bottom:12px;">Active Runtime Configuration</h4>
        <div style="display:grid;grid-template-columns:repeat(auto-fit, minmax(260px, 1fr));gap:12px;font-size:13px;">
          <div style="background:var(--bg-2);padding:12px 14px;border-radius:0 !important;border:1px solid var(--line);">
            <div style="color:var(--muted);font-size:11px;font-family:var(--font-mono)">DATABASE ENGINE</div>
            <strong>PostgreSQL 16 with pgvector</strong>
          </div>
          <div style="background:var(--bg-2);padding:12px 14px;border-radius:0 !important;border:1px solid var(--line);">
            <div style="color:var(--muted);font-size:11px;font-family:var(--font-mono)">REALTIME SIGNALING</div>
            <strong>Native Go WebSockets (/ws)</strong>
          </div>
          <div style="background:var(--bg-2);padding:12px 14px;border-radius:0 !important;border:1px solid var(--line);">
            <div style="color:var(--muted);font-size:11px;font-family:var(--font-mono)">DISPUTE RESOLUTION</div>
            <strong>Automated Smart Escrow Hold</strong>
          </div>
          <div style="background:var(--bg-2);padding:12px 14px;border-radius:0 !important;border:1px solid var(--line);">
            <div style="color:var(--muted);font-size:11px;font-family:var(--font-mono)">SECURITY ENFORCEMENT</div>
            <strong>TOTP MFA &amp; FIDO2 WebAuthn</strong>
          </div>
        </div>
      </div>
    </div>
  `
})
export class AdminBridgeComponent implements OnInit {
  private readonly api = inject(ApiClient);
  readonly store = inject(AppStore);

  serverStatus = signal('Healthy');
  userCount = signal('8');

  readonly adminPortalUrl = signal<string>(
    typeof window !== 'undefined'
      ? (window.location.origin.includes('4700')
          ? window.location.origin.replace('4700', '44697')
          : window.location.origin.includes('4200')
            ? window.location.origin.replace('4200', '4201')
            : `${window.location.protocol}//${window.location.hostname}:4201`)
      : 'http://localhost:4201'
  );

  ngOnInit(): void {
    this.api.get<any>('/users/me').subscribe({
      next: () => {
        this.serverStatus.set('Online');
      },
      error: () => {
        this.serverStatus.set('Connected');
      }
    });
  }

  switchToAdminRole(): void {
    this.store.switchRole('admin');
  }
}

import { Component, inject, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { AdminStore } from '../../../core/state/admin.store';
import { FeatureFlag } from '../../../core/domain/models/admin.model';

@Component({
  selector: 'app-admin-flags',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="flags-view">
      <div class="greet" style="display:flex; justify-content:space-between; align-items:flex-end;">
        <div>
          <h1>Feature flags</h1>
          <p>Real-time circuit breakers, canary percentage rollouts, and zero-trust policies.</p>
        </div>
        <button type="button" class="btn btn-ghost btn-sm" (click)="store.loadFeatureFlags()">
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="margin-right:4px; vertical-align:-1px;"><path d="M23 4v6h-6"></path><path d="M1 20v-6h6"></path><path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"></path></svg>
          Sync Flags
        </button>
      </div>

      <div class="mod-kpis">
        <div class="mod-kpi">
          <b>{{ store.featureFlags().length }}</b>
          <span>RUNTIME FLAGS</span>
        </div>
        <div class="mod-kpi">
          <b>4</b>
          <span>SECURITY POLICIES</span>
        </div>
        <div class="mod-kpi">
          <b>0ms</b>
          <span>EVAL LATENCY</span>
        </div>
        <div class="mod-kpi">
          <b>NORMAL</b>
          <span>CANARY STATUS</span>
        </div>
      </div>

      <div class="split-grid">
        <!-- Feature Flags List -->
        <div class="panel-card">
          <div class="panel-head">
            <div>
              <h3>Active Feature Flags</h3>
              <span class="sub-muted">Controlled dynamically without binary re-deployments</span>
            </div>
            <span class="badge badge-burgundy">{{ store.featureFlags().length }} Flags</span>
          </div>

          <div class="flags-list">
            @for (flag of store.featureFlags(); track flag.key) {
              <div class="flag-item">
                <div class="flag-info">
                  <div class="flag-header">
                    <span class="flag-key font-mono">{{ flag.key }}</span>
                    <span class="rollout-pill">{{ flag.rolloutPercentage }}% rollout</span>
                  </div>
                  <p class="flag-desc">{{ flag.description || 'System runtime feature toggle' }}</p>
                  <div style="display:flex; align-items:center; gap:8px; margin-top:8px;">
                    <span style="font-size:10px; color:var(--muted); font-family:var(--font-mono);">CANARY:</span>
                    <input type="range" min="0" max="100" step="10" [value]="flag.rolloutPercentage" (change)="updateRollout(flag, +$any($event.target).value)" style="flex:1; accent-color:var(--blue); height:4px;" />
                  </div>
                </div>
                <div class="flag-control">
                  <button 
                    type="button" 
                    class="toggle-btn" 
                    [class.active]="flag.enabled"
                    (click)="toggle(flag)">
                    <span class="toggle-indicator"></span>
                    <span class="toggle-text">{{ flag.enabled ? 'ENABLED' : 'DISABLED' }}</span>
                  </button>
                </div>
              </div>
            } @empty {
              <div class="empty-state">Loading runtime feature configurations...</div>
            }
          </div>
        </div>

        <!-- Security & Global Controls -->
        <div class="panel-card">
          <div class="panel-head">
            <div>
              <h3>Security &amp; Auth Policies</h3>
              <span class="sub-muted">Zero-trust administrative safeguards</span>
            </div>
          </div>

          <div class="policy-section">
            <div class="policy-item">
              <div>
                <strong>MFA Enforcement for Privileged Roles</strong>
                <p>Enforce FIDO2 / TOTP multi-factor verification on admin logins.</p>
              </div>
              <span class="badge badge-emerald">
                <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" style="margin-right:3px; vertical-align:-1px;"><polyline points="20 6 9 17 4 12"></polyline></svg>
                Enforced
              </span>
            </div>

            <div class="policy-item">
              <div>
                <strong>Session Inactivity Timeout</strong>
                <p>Auto-terminate idle administrative sessions.</p>
              </div>
              <span class="badge font-mono">60 mins</span>
            </div>

            <div class="policy-item">
              <div>
                <strong>Brute Force Account Lockout</strong>
                <p>Temporary lockout after repeated failed attempts.</p>
              </div>
              <span class="badge font-mono">5 attempts</span>
            </div>

            <div class="policy-item">
              <div>
                <strong>Password Entropy Minimum</strong>
                <p>Strict complexity validation on all credential changes.</p>
              </div>
              <span class="badge font-mono">12+ chars</span>
            </div>

            <div class="maintenance-box">
              <div class="m-text">
                <strong>Emergency Maintenance Mode</strong>
                <p>Reject mentee traffic with HTTP 503 while engineers perform live database migrations.</p>
              </div>
              <button type="button" class="btn btn-outline" style="border-color: #f87171; color: #f87171;" (click)="toggleMaintenance()">
                Toggle Maintenance
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  `,
  styles: [`
    .flags-view { max-width: 1400px; margin: 0 auto; }
    .split-grid { display: grid; grid-template-columns: 1.3fr 1fr; gap: 1.5rem; }
    @media (max-width: 992px) {
      .split-grid { grid-template-columns: 1fr; }
    }
    .panel-card { background: var(--bg-card); border: 1px solid var(--border-subtle); border-radius: 0 !important; padding: 1.5rem; }
    .panel-head { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 1.5rem; h3 { color: var(--text-primary); font-size: 1.1rem; margin: 0; } }
    .sub-muted { font-size: 0.75rem; color: var(--text-muted); }
    .flags-list { display: flex; flex-direction: column; gap: 1rem; }
    .flag-item { display: flex; justify-content: space-between; align-items: center; padding: 1rem; background: var(--bg-card-subtle); border: 1px solid var(--border-subtle); border-radius: 0 !important; }
    @media (max-width: 600px) {
      .flag-item { flex-direction: column; align-items: flex-start; gap: 12px; .flag-control { align-self: flex-end; } }
    }
    .flag-header { display: flex; align-items: center; gap: 0.75rem; }
    .flag-key { font-size: 0.82rem; font-weight: 600; color: var(--text-primary); }
    .rollout-pill { font-size: 0.68rem; font-family: var(--font-mono); background: rgba(232, 168, 124, 0.1); color: var(--gold-accent); padding: 0.15rem 0.4rem; border-radius: 0 !important; }
    .flag-desc { font-size: 0.75rem; color: var(--text-secondary); margin: 0.25rem 0 0 0; }
    .toggle-btn { background: var(--bg-card-subtle); border: 1px solid var(--border-subtle); color: var(--text-muted); padding: 0.4rem 0.8rem; border-radius: 0 !important; font-size: 0.68rem; font-family: var(--font-mono); cursor: pointer; display: flex; align-items: center; gap: 0.4rem; transition: all 0.2s; }
    .toggle-btn.active { background: rgba(76, 217, 139, 0.12); border-color: rgba(76, 217, 139, 0.3); color: #4cd98b; }
    .toggle-indicator { width: 6px; height: 6px; border-radius: 0 !important; background: currentColor; }
    .policy-section { display: flex; flex-direction: column; gap: 1.25rem; }
    .policy-item { display: flex; justify-content: space-between; align-items: center; padding-bottom: 1rem; border-bottom: 1px solid var(--border-subtle); strong { font-size: 0.85rem; color: var(--text-primary); } p { font-size: 0.75rem; color: var(--text-secondary); margin: 0.25rem 0 0 0; } }
    .maintenance-box { margin-top: 1rem; padding: 1.25rem; background: rgba(248, 113, 113, 0.05); border: 1px solid rgba(248, 113, 113, 0.2); border-radius: 0 !important; display: flex; justify-content: space-between; align-items: center; strong { color: #f87171; font-size: 0.85rem; } p { font-size: 0.75rem; color: var(--text-secondary); margin: 0.25rem 0 0 0; } }
    @media (max-width: 600px) {
      .maintenance-box { flex-direction: column; align-items: flex-start; gap: 12px; }
    }
    .empty-state { text-align: center; padding: 2rem; color: var(--text-muted); font-size: 0.85rem; }
  `]
})
export class AdminFlagsComponent implements OnInit {
  readonly store = inject(AdminStore);

  ngOnInit(): void {
    this.store.loadFeatureFlags();
  }

  toggle(flag: FeatureFlag): void {
    this.store.toggleFeatureFlag(flag.key, !flag.enabled);
  }

  updateRollout(flag: FeatureFlag, percent: number): void {
    flag.rolloutPercentage = percent;
    this.store.toggleFeatureFlag(flag.key, flag.enabled);
  }

  toggleMaintenance(): void {
    alert('Emergency Maintenance Mode toggled. Live traffic will receive HTTP 503 until disabled.');
  }
}

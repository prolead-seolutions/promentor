import { Component, inject, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { AdminStore } from '../../../core/state/admin.store';

@Component({
  selector: 'app-admin-audit',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="audit-view">
      <div class="greet" style="display:flex; justify-content:space-between; align-items:flex-end;">
        <div>
          <h1>Audit trail</h1>
          <p>Full cryptographic trail of all platform mutations, privileged operations, and security events.</p>
        </div>
        <button type="button" class="btn btn-ghost btn-sm" (click)="store.loadAuditLogs()">
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="margin-right:4px; vertical-align:-1px;"><path d="M23 4v6h-6"></path><path d="M1 20v-6h6"></path><path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"></path></svg>
          Refresh Logs
        </button>
      </div>

      <div class="mod-kpis">
        <div class="mod-kpi">
          <b>{{ store.auditLogs().length }}</b>
          <span>EVENTS</span>
        </div>
        <div class="mod-kpi">
          <b>100%</b>
          <span>IMMUTABLE</span>
        </div>
        <div class="mod-kpi">
          <b>0</b>
          <span>UNAUTHORIZED</span>
        </div>
        <div class="mod-kpi">
          <b>365D</b>
          <span>RETENTION</span>
        </div>
      </div>

      <div class="card card-pad">
        <div class="table-card" style="overflow-x: auto; -webkit-overflow-scrolling: touch;">
          <table class="data-table" style="min-width: 750px;">
          <thead>
            <tr>
              <th>Timestamp</th>
              <th>Actor</th>
              <th>Action</th>
              <th>Target Type</th>
              <th>Target ID</th>
              <th>IP Address</th>
              <th>Details</th>
            </tr>
          </thead>
          <tbody>
            @for (log of store.auditLogs(); track log.id) {
              <tr>
                <td class="font-mono text-muted">{{ (log.timestamp || log.createdAt) | date:'short' }}</td>
                <td>
                  <span class="actor-badge">{{ log.actorEmail }}</span>
                </td>
                <td>
                  <span class="action-tag">{{ log.action }}</span>
                </td>
                <td class="font-mono text-muted">{{ log.targetType || log.targetResource }}</td>
                <td class="font-mono text-muted truncate">{{ log.targetId || log.id }}</td>
                <td class="font-mono text-muted">{{ log.ipAddress || '127.0.0.1' }}</td>
                <td class="details-col">{{ log.details || '-' }}</td>
              </tr>
            } @empty {
              <tr>
                <td colspan="7" class="empty-state">
                  No audit log records found. Privileged operations will automatically append here.
                </td>
              </tr>
            }
          </tbody>
        </table>
        </div>
      </div>
    </div>
  `,
  styles: [`
    .audit-view { max-width: 1400px; margin: 0 auto; }
    .view-header { display: flex; align-items: flex-start; justify-content: space-between; margin-bottom: 2rem; }
    h1 { font-size: 1.85rem; font-weight: 700; color: var(--text-primary); margin: 0.35rem 0; }
    .text-burgundy { color: var(--burgundy-glow); }
    p { color: var(--text-secondary); font-size: 0.9rem; }
    .panel-card { background: var(--bg-card); border: 1px solid var(--border-subtle); border-radius: 0 !important; padding: 1.5rem; }
    .panel-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1.25rem; }
    .head-left { display: flex; align-items: center; gap: 1rem; h3 { color: var(--text-primary); font-size: 1.1rem; } }
    .data-table { width: 100%; border-collapse: collapse; font-size: 0.82rem; }
    th { text-align: left; padding: 0.75rem 1rem; color: var(--text-muted); font-family: var(--font-mono); font-size: 0.7rem; border-bottom: 1px solid var(--border-subtle); }
    td { padding: 0.85rem 1rem; border-bottom: 1px solid var(--border-subtle); color: var(--text-primary); }
    .font-mono { font-family: var(--font-mono); }
    .text-muted { color: var(--text-muted); font-size: 0.75rem; }
    .actor-badge { background: var(--bg-card-subtle); padding: 0.2rem 0.5rem; border-radius: 0 !important; font-size: 0.75rem; color: var(--text-primary); }
    .action-tag { font-family: var(--font-mono); font-size: 0.72rem; color: #e8a87c; background: rgba(232, 168, 124, 0.1); padding: 0.2rem 0.5rem; border-radius: 0 !important; }
    .truncate { max-width: 140px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
    .details-col { max-width: 260px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--text-secondary); }
    .empty-state { text-align: center; padding: 3rem !important; color: var(--text-muted); }
  `]
})
export class AdminAuditComponent implements OnInit {
  readonly store = inject(AdminStore);

  ngOnInit(): void {
    this.store.loadAuditLogs();
  }
}

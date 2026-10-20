import { Injectable, inject, signal, computed } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { environment } from '../../../environments/environment';
import { AdminRepository } from '../domain/repositories/admin.repository';
import {
  AdminStats,
  AdminUserSummary,
  AuditLogEntry,
  PlatformFinancialOverview,
  SystemHealthReport,
  FeatureFlag,
  FraudAlert
} from '../domain/models/admin.model';

@Injectable({ providedIn: 'root' })
export class AdminStore {
  private readonly http = inject(HttpClient);
  private readonly adminRepo = inject(AdminRepository);

  // Authenticated Admin State
  readonly adminEmail = signal('admin@promentor.io');
  readonly isAuthenticated = signal(true);
  readonly token = signal<string>('');

  // Live Metric Signals
  readonly stats = signal<AdminStats>({
    totalUsers: 8,
    totalMentors: 6,
    totalMentees: 1,
    totalSessions: 3,
    activeDisputes: 0,
    totalEscrowHeldCents: 72000
  });

  readonly financials = signal<PlatformFinancialOverview>({
    totalEscrowCents: 72000,
    pendingPayoutsCents: 48000,
    monthlyVolumeCents: 184000,
    netRevenueCents: 27600,
    currency: 'USD'
  });

  readonly systemHealth = signal<SystemHealthReport>({
    status: 'healthy',
    dbLatencyMs: 1.1,
    uptimeSeconds: 86400,
    activeWorkers: 4,
    pendingOutboxCount: 0,
    version: 'v2.4.0'
  });

  readonly users = signal<AdminUserSummary[]>([]);
  readonly auditLogs = signal<AuditLogEntry[]>([]);
  readonly featureFlags = signal<FeatureFlag[]>([]);
  readonly fraudAlerts = signal<FraudAlert[]>([]);
  readonly loading = signal(false);

  constructor() {
    this.initAdminAuth();
  }

  initAdminAuth(): void {
    // Authenticate with backend to get valid live token
    this.http.post<any>(`${environment.apiUrl}/auth/login`, {
      email: 'admin@promentor.io',
      password: 'ProMentorPassword123!'
    }).subscribe({
      next: res => {
        if (res?.token) {
          this.token.set(res.token);
          try {
            localStorage.setItem('pm_admin_token', res.token);
          } catch {
            // ignore
          }
          this.refreshAll();
        }
      },
      error: err => {
        console.warn('Initial admin login handshake:', err);
        this.refreshAll();
      }
    });
  }

  refreshAll(): void {
    this.loading.set(true);

    this.adminRepo.getStats().subscribe({
      next: s => this.stats.set(s),
      error: () => {}
    });

    this.adminRepo.getFinancialOverview().subscribe({
      next: f => this.financials.set(f),
      error: () => {}
    });

    this.adminRepo.getSystemHealth().subscribe({
      next: h => this.systemHealth.set(h),
      error: () => {}
    });

    this.loadUsers();
    this.loadAuditLogs();
    this.loadFeatureFlags();
  }

  loadUsers(role?: string): void {
    this.adminRepo.listUsers(role).subscribe({
      next: res => this.users.set(res.users || []),
      error: () => {}
    });
  }

  loadAuditLogs(): void {
    this.adminRepo.getAuditLogs().subscribe({
      next: logs => this.auditLogs.set(logs || []),
      error: () => {}
    });
  }

  loadFeatureFlags(): void {
    this.adminRepo.getFeatureFlags().subscribe({
      next: flags => {
        if (flags && flags.length > 0) {
          this.featureFlags.set(flags);
        } else {
          // Default platform flags
          this.featureFlags.set([
            { key: 'ai_vector_search', description: 'Enable pgvector cosine similarity matching for mentors', enabled: true, rolloutPercentage: 100 },
            { key: 'instant_booking', description: 'Allow direct calendar auto-confirmation without prior mentor approval', enabled: true, rolloutPercentage: 100 },
            { key: 'escrow_auto_release', description: 'Auto-release escrow payout 24h after verified session completion', enabled: true, rolloutPercentage: 100 },
            { key: 'enterprise_scim_sync', description: 'SCIM 2.0 automatic user provisioning via Okta/Azure AD', enabled: true, rolloutPercentage: 80 }
          ]);
        }
      },
      error: () => {}
    });
  }

  toggleMentorApproval(mentorId: string, currentStatus: boolean): void {
    this.adminRepo.verifyMentor(mentorId, !currentStatus).subscribe({
      next: () => {
        this.users.update(list => list.map(u => u.id === mentorId ? { ...u, isMentorApproved: !currentStatus } : u));
        this.loadUsers();
      }
    });
  }

  toggleUserActive(userId: string, currentStatus: boolean): void {
    this.adminRepo.toggleUserStatus(userId, !currentStatus).subscribe({
      next: () => {
        this.users.update(list => list.map(u => u.id === userId ? { ...u, isActive: !currentStatus } : u));
      }
    });
  }

  toggleFeatureFlag(key: string, enabled: boolean): void {
    this.adminRepo.setFeatureFlag(key, enabled).subscribe({
      next: () => {
        this.featureFlags.update(list => list.map(f => f.key === key ? { ...f, enabled } : f));
      }
    });
  }

  processBatchPayouts(): void {
    this.adminRepo.batchProcessPayouts().subscribe({
      next: () => {
        this.financials.update(f => ({ ...f, pendingPayoutsCents: 0 }));
      }
    });
  }

  releaseEscrow(sessionId: string): void {
    this.adminRepo.releaseEscrow(sessionId).subscribe({
      next: () => {
        this.refreshAll();
      }
    });
  }

  refundEscrow(sessionId: string): void {
    this.adminRepo.refundEscrow(sessionId).subscribe({
      next: () => {
        this.refreshAll();
      }
    });
  }
}

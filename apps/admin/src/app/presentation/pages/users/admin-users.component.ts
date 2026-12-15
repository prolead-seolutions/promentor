import { Component, inject, signal, computed, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AdminStore } from '../../../core/state/admin.store';
import { AdminUserSummary, MentorApplication, AdminRole, MentorReliabilityScorecard } from '../../../core/domain/models/admin.model';
import { environment } from '@env/environment';

@Component({
  selector: 'app-admin-users',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './admin-users.component.html',
  styleUrl: './admin-users.component.scss'
})
export class AdminUsersComponent implements OnInit {
  readonly store = inject(AdminStore);

  readonly activeMainTab = signal<'mentees' | 'reliability' | 'rbac'>('mentees');
  readonly selectedRole = signal<string>('all');
  readonly searchQuery = signal<string>('');
  readonly selectedUser = signal<AdminUserSummary | null>(null);
  readonly actionToast = signal<string | null>(null);
  readonly strikeReason = signal<string>('');
  readonly commissionOverride = signal<number>(15);
  readonly isProcessing = signal<boolean>(false);

  // RBAC Form State
  readonly adminRoles = computed(() => this.store.adminRoles());
  readonly availablePermissions = computed(() => this.store.availablePermissions());
  readonly mentorReliabilityList = computed(() => this.store.mentorReliability());

  readonly showCreateRoleModal = signal<boolean>(false);
  readonly newRoleName = signal<string>('');
  readonly newRoleDescription = signal<string>('');
  readonly selectedPermissions = signal<string[]>([]);

  ngOnInit(): void {
    this.store.loadMentorApplications();
    this.store.loadRolesAndPermissions();
    this.store.loadMentorReliability();
  }

  switchMainTab(tab: 'mentees' | 'reliability' | 'rbac'): void {
    this.activeMainTab.set(tab);
    if (tab === 'reliability') {
      this.store.loadMentorReliability();
    } else if (tab === 'rbac') {
      this.store.loadRolesAndPermissions();
    }
  }

  togglePermissionSelection(perm: string): void {
    const current = this.selectedPermissions();
    if (current.includes(perm)) {
      this.selectedPermissions.set(current.filter(p => p !== perm));
    } else {
      this.selectedPermissions.set([...current, perm]);
    }
  }

  openCreateRoleModal(): void {
    this.newRoleName.set('');
    this.newRoleDescription.set('');
    this.selectedPermissions.set(['users:read', 'sessions:read']);
    this.showCreateRoleModal.set(true);
  }

  closeCreateRoleModal(): void {
    this.showCreateRoleModal.set(false);
  }

  saveNewRole(): void {
    const name = this.newRoleName().trim();
    if (!name) return;
    this.store.createAdminRole({
      name,
      description: this.newRoleDescription().trim() || 'Custom administrative privilege profile',
      permissions: this.selectedPermissions()
    }, () => {
      this.closeCreateRoleModal();
      this.actionToast.set(`Role "${name}" successfully registered.`);
    });
  }

  deleteRole(role: AdminRole): void {
    this.store.deleteAdminRole(role.id, () => {
      this.actionToast.set(`Role "${role.name}" deleted.`);
    });
  }

  getUserApplication(userId: string): MentorApplication | undefined {
    return this.store.mentorApplications().find(a => a.user_id === userId);
  }

  getCredentialUrl(url?: string): string | null {
    if (!url) return null;
    if (url.startsWith('http://') || url.startsWith('https://')) return url;
    const baseUrl = environment.apiUrl.replace(/\/api\/v1\/?$/, '');
    if (url.startsWith('/uploads')) return `${baseUrl}${url}`;
    return `${baseUrl}/uploads/${url}`;
  }

  toggleMentorApproval(user: AdminUserSummary): void {
    this.isProcessing.set(true);
    const targetStatus = !user.isMentorApproved;
    this.store.toggleMentorApproval(user.id, user.isMentorApproved);
    setTimeout(() => {
      user.isMentorApproved = targetStatus;
      this.isProcessing.set(false);
      this.actionToast.set(`Mentor accreditation ${targetStatus ? 'APPROVED & VERIFIED' : 'REVOKED'}`);
    }, 400);
  }

  onFilterRole(role: string): void {
    this.selectedRole.set(role);
    this.store.loadUsers(role);
  }

  filteredUsers(): AdminUserSummary[] {
    const list = this.store.users();
    const q = this.searchQuery().toLowerCase().trim();
    if (!q) return list;
    return list.filter(u =>
      u.email.toLowerCase().includes(q) ||
      (u.firstName && u.firstName.toLowerCase().includes(q)) ||
      (u.lastName && u.lastName.toLowerCase().includes(q)) ||
      (u.industry && u.industry.toLowerCase().includes(q))
    );
  }

  openUserDrawer(user: AdminUserSummary): void {
    this.selectedUser.set(user);
    this.actionToast.set(null);
    this.strikeReason.set('');
    this.commissionOverride.set(user.commissionRateOverride || 15);
    if (user.role === 'mentor' || user.isMentorApproved) {
      this.store.loadMentorQuality(user.id);
    }
  }

  closeUserDrawer(): void {
    this.selectedUser.set(null);
  }

  toggleActive(user: AdminUserSummary): void {
    this.isProcessing.set(true);
    this.store.toggleUserActive(user.id, user.isActive);
    setTimeout(() => {
      user.isActive = !user.isActive;
      this.actionToast.set(`Account status updated to ${user.isActive ? 'ACTIVE' : 'SUSPENDED'}`);
      this.isProcessing.set(false);
    }, 400);
  }

  impersonate(user: AdminUserSummary): void {
    this.isProcessing.set(true);
    this.store.impersonateUser(user.id).subscribe({
      next: res => {
        this.isProcessing.set(false);
        this.actionToast.set(`Impersonation session created for ${user.email}`);
        try {
          const targetUrl = `http://localhost:4200/login?impersonate_token=${encodeURIComponent(res.token)}&redirect=/mentee/dashboard`;
          window.open(targetUrl, '_blank');
        } catch {
          this.actionToast.set(`Token generated: ${res.token.slice(0, 16)}...`);
        }
      },
      error: () => {
        this.isProcessing.set(false);
        this.actionToast.set('Impersonation token exchange failed');
      }
    });
  }

  revokeSessions(user: AdminUserSummary): void {
    this.isProcessing.set(true);
    this.store.revokeSessions(user.id).subscribe({
      next: () => {
        this.isProcessing.set(false);
        this.actionToast.set(`All active sessions & tokens revoked for ${user.email}`);
      },
      error: () => {
        this.isProcessing.set(false);
        this.actionToast.set('Failed to revoke sessions');
      }
    });
  }

  forcePasswordReset(user: AdminUserSummary): void {
    this.isProcessing.set(true);
    this.store.forcePasswordReset(user.id).subscribe({
      next: () => {
        this.isProcessing.set(false);
        this.actionToast.set(`Secure password reset instructions dispatched to ${user.email}`);
      },
      error: () => {
        this.isProcessing.set(false);
        this.actionToast.set('Password reset trigger failed');
      }
    });
  }

  toggleShadowban(user: AdminUserSummary): void {
    this.isProcessing.set(true);
    const newStatus = !user.isShadowbanned;
    this.store.shadowbanUser(user.id, newStatus).subscribe({
      next: () => {
        user.isShadowbanned = newStatus;
        this.isProcessing.set(false);
        this.actionToast.set(`Shadowban ${newStatus ? 'ENABLED' : 'DISABLED'} for ${user.email}`);
      },
      error: () => {
        this.isProcessing.set(false);
        this.actionToast.set('Shadowban update failed');
      }
    });
  }

  issueStrike(user: AdminUserSummary): void {
    const reason = this.strikeReason().trim() || 'Code of conduct violation';
    this.isProcessing.set(true);
    this.store.issueUserStrike(user.id, reason, 'warning').subscribe({
      next: () => {
        this.isProcessing.set(false);
        this.strikeReason.set('');
        this.actionToast.set(`Official strike recorded: "${reason}"`);
      },
      error: () => {
        this.isProcessing.set(false);
        this.actionToast.set('Strike logging failed');
      }
    });
  }

  changeRole(user: AdminUserSummary, newRole: string): void {
    this.isProcessing.set(true);
    this.store.assignUserRole(user.id, newRole).subscribe({
      next: () => {
        user.role = newRole as any;
        this.isProcessing.set(false);
        this.actionToast.set(`Role reassigned to ${newRole.toUpperCase()}`);
        this.store.loadUsers(this.selectedRole());
      },
      error: () => {
        this.isProcessing.set(false);
        this.actionToast.set('Role assignment failed');
      }
    });
  }

  saveCommission(user: AdminUserSummary): void {
    this.isProcessing.set(true);
    this.store.updateMentorCommission(user.id, this.commissionOverride()).subscribe({
      next: () => {
        user.commissionRateOverride = this.commissionOverride();
        this.isProcessing.set(false);
        this.actionToast.set(`Platform commission set to ${this.commissionOverride()}%`);
      },
      error: () => {
        this.isProcessing.set(false);
        this.actionToast.set('Commission update failed');
      }
    });
  }
}

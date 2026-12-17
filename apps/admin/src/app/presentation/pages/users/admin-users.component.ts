import { Component, inject, signal, computed, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { AdminStore } from '../../../core/state/admin.store';
import { AdminRole } from '../../../core/domain/models/admin.model';

@Component({
  selector: 'app-admin-users',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './admin-users.component.html',
  styleUrl: './admin-users.component.scss'
})
export class AdminUsersComponent implements OnInit {
  readonly store = inject(AdminStore);

  readonly activeMainTab = signal<'mentees' | 'reliability' | 'rbac'>('mentees');
  readonly selectedRole = signal<string>('all');
  readonly searchQuery = signal<string>('');
  readonly page = signal<number>(1);
  private searchTimer: ReturnType<typeof setTimeout> | null = null;
  readonly totalPages = computed(() => Math.max(1, Math.ceil(this.store.usersTotal() / 20)));
  readonly pageRangeLabel = computed(() => {
    const total = this.store.usersTotal();
    if (total === 0) return 'No users';
    const from = (this.page() - 1) * 20 + 1;
    const to = Math.min(total, this.page() * 20);
    return `Showing ${from}–${to} of ${total}`;
  });
  readonly actionToast = signal<string | null>(null);

  // RBAC Form State
  readonly adminRoles = computed(() => this.store.adminRoles());
  readonly availablePermissions = computed(() => this.store.availablePermissions());
  readonly mentorReliabilityList = computed(() => this.store.mentorReliability());

  readonly showCreateRoleModal = signal<boolean>(false);
  readonly newRoleName = signal<string>('');
  readonly newRoleDescription = signal<string>('');
  readonly selectedPermissions = signal<string[]>([]);

  ngOnInit(): void {
    this.reload();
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

  onFilterRole(role: string): void {
    this.selectedRole.set(role);
    this.page.set(1);
    this.reload();
  }

  onSearch(value: string): void {
    this.searchQuery.set(value);
    if (this.searchTimer) clearTimeout(this.searchTimer);
    this.searchTimer = setTimeout(() => {
      this.page.set(1);
      this.reload();
    }, 300);
  }

  goToPage(page: number): void {
    this.page.set(Math.min(Math.max(1, page), this.totalPages()));
    this.reload();
  }

  private reload(): void {
    this.store.loadUsers(this.selectedRole(), this.page(), this.searchQuery());
  }
}

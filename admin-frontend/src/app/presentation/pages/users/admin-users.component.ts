import { Component, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AdminStore } from '../../../core/state/admin.store';
import { AdminUserSummary } from '../../../core/domain/models/admin.model';

@Component({
  selector: 'app-admin-users',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './admin-users.component.html',
  styleUrl: './admin-users.component.scss'
})
export class AdminUsersComponent {
  readonly store = inject(AdminStore);
  readonly selectedRole = signal<string>('all');
  readonly searchQuery = signal<string>('');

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
}

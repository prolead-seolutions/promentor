import { Routes } from '@angular/router';
import { adminAuthGuard } from './core/infrastructure/auth/admin-auth.guard';
import { AdminShellComponent } from './presentation/layouts/admin-shell/admin-shell.component';
import { AdminDashboardComponent } from './presentation/pages/dashboard/admin-dashboard.component';
import { AdminUsersComponent } from './presentation/pages/users/admin-users.component';
import { AdminFinanceComponent } from './presentation/pages/finance/admin-finance.component';
import { AdminAuditComponent } from './presentation/pages/audit/admin-audit.component';
import { AdminFlagsComponent } from './presentation/pages/flags/admin-flags.component';
import { AdminLoginComponent } from './presentation/pages/login/admin-login.component';

export const routes: Routes = [
  {
    path: 'login',
    component: AdminLoginComponent
  },
  {
    path: '',
    component: AdminShellComponent,
    canActivate: [adminAuthGuard],
    children: [
      { path: '', redirectTo: 'dashboard', pathMatch: 'full' },
      { path: 'dashboard', component: AdminDashboardComponent },
      { path: 'users', component: AdminUsersComponent },
      { path: 'finance', component: AdminFinanceComponent },
      { path: 'audit', component: AdminAuditComponent },
      { path: 'flags', component: AdminFlagsComponent }
    ]
  },
  { path: '**', redirectTo: '' }
];

import { Routes } from '@angular/router';
import { adminAuthGuard } from './core/infrastructure/auth/admin-auth.guard';
import { AdminShellComponent } from './presentation/layouts/admin-shell/admin-shell.component';

export const routes: Routes = [
  {
    path: 'login',
    loadComponent: () => import('./presentation/pages/login/admin-login.component').then(m => m.AdminLoginComponent)
  },
  {
    path: '',
    component: AdminShellComponent,
    canActivate: [adminAuthGuard],
    children: [
      { path: '', redirectTo: 'dashboard', pathMatch: 'full' },
      {
        path: 'dashboard',
        loadComponent: () => import('./presentation/pages/dashboard/admin-dashboard.component').then(m => m.AdminDashboardComponent)
      },
      {
        path: 'applications',
        loadComponent: () => import('./presentation/pages/applications/admin-applications.component').then(m => m.AdminApplicationsComponent)
      },
      {
        path: 'users',
        loadComponent: () => import('./presentation/pages/users/admin-users.component').then(m => m.AdminUsersComponent)
      },
      {
        path: 'users/:id',
        loadComponent: () => import('./presentation/pages/users/user-detail/admin-user-detail.component').then(m => m.AdminUserDetailComponent)
      },
      {
        path: 'sessions-ops',
        loadComponent: () => import('./presentation/pages/sessions-ops/admin-sessions-ops.component').then(m => m.AdminSessionsOpsComponent)
      },
      {
        path: 'finance',
        loadComponent: () => import('./presentation/pages/finance/admin-finance.component').then(m => m.AdminFinanceComponent)
      },
      {
        path: 'ai-governance',
        loadComponent: () => import('./presentation/pages/ai-governance/admin-ai-governance.component').then(m => m.AdminAiGovernanceComponent)
      },
      {
        path: 'enterprise',
        loadComponent: () => import('./presentation/pages/enterprise/admin-enterprise.component').then(m => m.AdminEnterpriseComponent)
      },
      {
        path: 'curriculum',
        loadComponent: () => import('./presentation/pages/curriculum/admin-curriculum.component').then(m => m.AdminCurriculumComponent)
      },
      {
        path: 'moderation',
        loadComponent: () => import('./presentation/pages/moderation/admin-moderation.component').then(m => m.AdminModerationComponent)
      },
      {
        path: 'marketing',
        loadComponent: () => import('./presentation/pages/marketing/admin-marketing.component').then(m => m.AdminMarketingComponent)
      },
      {
        path: 'cms',
        loadComponent: () => import('./presentation/pages/marketing/admin-marketing.component').then(m => m.AdminMarketingComponent)
      },
      {
        path: 'site-info',
        loadComponent: () => import('./presentation/pages/marketing/admin-marketing.component').then(m => m.AdminMarketingComponent)
      },
      {
        path: 'flags',
        loadComponent: () => import('./presentation/pages/flags/admin-flags.component').then(m => m.AdminFlagsComponent)
      },
      {
        path: 'system',
        loadComponent: () => import('./presentation/pages/system/admin-system.component').then(m => m.AdminSystemComponent)
      },
      {
        path: 'audit',
        loadComponent: () => import('./presentation/pages/audit/admin-audit.component').then(m => m.AdminAuditComponent)
      }
    ]
  },
  { path: '**', redirectTo: '' }
];

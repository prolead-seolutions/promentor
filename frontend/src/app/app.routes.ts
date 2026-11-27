import { Routes } from '@angular/router';
import { authGuard, roleGuard, mentorApprovalGuard } from './core/infrastructure/auth/auth.guard';

export const routes: Routes = [
  // Public & Marketing Pages
  {
    path: '',
    loadComponent: () => import('./presentation/pages/public/landing/landing.component').then(m => m.LandingComponent)
  },
  {
    path: 'how-it-works',
    loadComponent: () => import('./presentation/pages/public/how-it-works/how-it-works.component').then(m => m.HowItWorksComponent)
  },
  {
    path: 'mentors',
    loadComponent: () => import('./presentation/pages/public/mentors/mentors.component').then(m => m.PublicMentorsComponent)
  },
  {
    path: 'pricing',
    loadComponent: () => import('./presentation/pages/public/pricing/pricing.component').then(m => m.PricingComponent)
  },
  {
    path: 'login',
    loadComponent: () => import('./presentation/pages/public/auth/login/login.component').then(m => m.LoginComponent)
  },
  {
    path: 'signup',
    loadComponent: () => import('./presentation/pages/public/auth/signup/signup.component').then(m => m.SignupComponent)
  },
  {
    path: 'forgot-password',
    loadComponent: () => import('./presentation/pages/public/auth/forgot-password/forgot-password.component').then(m => m.ForgotPasswordComponent)
  },
  {
    path: 'reset-password',
    loadComponent: () => import('./presentation/pages/public/auth/reset-password/reset-password.component').then(m => m.ResetPasswordComponent)
  },
  {
    path: 'verify-email',
    loadComponent: () => import('./presentation/pages/public/auth/verify-email/verify-email.component').then(m => m.VerifyEmailComponent)
  },
  {
    path: 'onboarding',
    loadComponent: () => import('./presentation/pages/public/onboarding/onboarding.component').then(m => m.OnboardingComponent)
  },

  // Prototype Hub & Design Kit
  {
    path: 'hub',
    redirectTo: '',
    pathMatch: 'full'
  },
  {
    path: 'kit',
    loadComponent: () => import('./presentation/pages/kit/kit.component').then(m => m.KitComponent)
  },

  // Member Domain (Protected)
  {
    path: 'member/dashboard',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/dashboard/dashboard.component').then(m => m.MemberDashboardComponent)
  },
  {
    path: 'member/discovery',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/discovery/discovery.component').then(m => m.DiscoveryComponent)
  },
  {
    path: 'member/ai-match',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/ai-match/ai-match.component').then(m => m.AiMatchComponent)
  },
  {
    path: 'member/mentor-profile',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/mentor-profile/mentor-profile.component').then(m => m.MentorProfileComponent)
  },
  {
    path: 'member/mentors/:id',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/mentor-profile/mentor-profile.component').then(m => m.MentorProfileComponent)
  },
  {
    path: 'member/booking',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/booking/booking.component').then(m => m.BookingComponent)
  },
  {
    path: 'member/payment',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/payment/payment.component').then(m => m.PaymentComponent)
  },
  {
    path: 'member/confirmed',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/confirmed/confirmed.component').then(m => m.ConfirmedComponent)
  },
  {
    path: 'member/sessions',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/sessions/sessions.component').then(m => m.SessionsComponent)
  },
  {
    path: 'member/calendar',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/sessions/sessions.component').then(m => m.SessionsComponent)
  },
  {
    path: 'member/session-room',
    canActivate: [authGuard, roleGuard(['mentee', 'mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/session-room/session-room.component').then(m => m.SessionRoomComponent)
  },
  {
    path: 'member/session-room/:id',
    canActivate: [authGuard, roleGuard(['mentee', 'mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/session-room/session-room.component').then(m => m.SessionRoomComponent)
  },
  {
    path: 'session-room/:id',
    redirectTo: 'member/session-room/:id',
    pathMatch: 'full'
  },
  {
    path: 'mentor/session-room',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/member/session-room/session-room.component').then(m => m.SessionRoomComponent)
  },
  {
    path: 'mentor/session-room/:id',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/member/session-room/session-room.component').then(m => m.SessionRoomComponent)
  },
  {
    path: 'member/review',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/review/review.component').then(m => m.ReviewComponent)
  },
  {
    path: 'member/progress',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/progress/progress.component').then(m => m.ProgressComponent)
  },
  {
    path: 'member/coach',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/coach/coach.component').then(m => m.CoachComponent)
  },
  {
    path: 'member/roadmap',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/roadmap/roadmap.component').then(m => m.RoadmapComponent)
  },
  {
    path: 'member/learning',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/learning/learning.component').then(m => m.LearningComponent)
  },
  {
    path: 'member/discussions',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/discussions/discussions.component').then(m => m.DiscussionsComponent)
  },
  {
    path: 'member/async-reviews',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/async-reviews/async-reviews.component').then(m => m.AsyncReviewsComponent)
  },
  {
    path: 'member/tasks',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/goal-tasks/goal-tasks.component').then(m => m.GoalTasksComponent)
  },
  {
    path: 'member/messages',
    canActivate: [authGuard, roleGuard(['mentee', 'mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/messages/messages.component').then(m => m.MessagesComponent)
  },
  {
    path: 'mentor/messages',
    canActivate: [authGuard, roleGuard(['mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/messages/messages.component').then(m => m.MessagesComponent)
  },
  {
    path: 'member/billing',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/billing/billing.component').then(m => m.BillingComponent)
  },
  {
    path: 'member/mentor/:id',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/mentor-profile/mentor-profile.component').then(m => m.MentorProfileComponent)
  },
  {
    path: 'member/complete',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/progress/progress.component').then(m => m.ProgressComponent)
  },
  {
    path: 'member/payments',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/billing/billing.component').then(m => m.BillingComponent)
  },
  {
    path: 'career-roadmap',
    redirectTo: 'member/roadmap',
    pathMatch: 'full'
  },
  {
    path: 'ai-coach',
    redirectTo: 'member/coach',
    pathMatch: 'full'
  },
  {
    path: 'learning-hub',
    redirectTo: 'member/learning',
    pathMatch: 'full'
  },
  {
    path: 'member-dashboard',
    redirectTo: 'member/dashboard',
    pathMatch: 'full'
  },
  {
    path: 'member-sessions',
    redirectTo: 'member/sessions',
    pathMatch: 'full'
  },
  {
    path: 'member-profile',
    redirectTo: 'member/profile',
    pathMatch: 'full'
  },
  {
    path: 'member/notifications',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/notifications/notifications.component').then(m => m.NotificationsComponent)
  },
  {
    path: 'member/profile',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/profile/profile.component').then(m => m.ProfileComponent)
  },
  {
    path: 'member/trust',
    canActivate: [authGuard, roleGuard(['mentee', 'mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/trust/trust.component').then(m => m.TrustCenterComponent)
  },
  {
    path: 'member/developer',
    canActivate: [authGuard, roleGuard(['mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/developer/developer.component').then(m => m.DeveloperPortalComponent)
  },
  {
    path: 'member/enterprise',
    canActivate: [authGuard, roleGuard(['mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/enterprise/enterprise.component').then(m => m.EnterpriseHubComponent)
  },
  {
    path: 'mentor/developer',
    canActivate: [authGuard, roleGuard(['mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/developer/developer.component').then(m => m.DeveloperPortalComponent)
  },
  {
    path: 'mentor/enterprise',
    canActivate: [authGuard, roleGuard(['mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/enterprise/enterprise.component').then(m => m.EnterpriseHubComponent)
  },
  {
    path: 'mentor/trust',
    canActivate: [authGuard, roleGuard(['mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/trust/trust.component').then(m => m.TrustCenterComponent)
  },

  // Mentor Domain (Public Onboarding & Welcome)
  {
    path: 'mentor/welcome',
    loadComponent: () => import('./presentation/pages/mentor/welcome/welcome.component').then(m => m.MentorWelcomeComponent)
  },
  {
    path: 'mentor/apply',
    loadComponent: () => import('./presentation/pages/mentor/apply/apply.component').then(m => m.MentorApplyComponent)
  },
  {
    path: 'mentor/submitted',
    loadComponent: () => import('./presentation/pages/mentor/submitted/submitted.component').then(m => m.MentorSubmittedComponent)
  },

  // Mentor Domain (Protected Portal)
  {
    path: 'mentor/activation',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/mentor/activation/activation.component').then(m => m.MentorActivationComponent)
  },
  {
    path: 'mentor/dashboard',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/mentor/dashboard/mentor-dashboard.component').then(m => m.MentorDashboardComponent)
  },
  {
    path: 'mentor/sessions',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/mentor/sessions/mentor-sessions.component').then(m => m.MentorSessionsComponent)
  },
  {
    path: 'mentor/profile',
    canActivate: [authGuard, roleGuard(['mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/mentor/profile/mentor-profile-setup.component').then(m => m.MentorProfileSetupComponent)
  },
  {
    path: 'mentor/prep',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/mentor/prep/prep.component').then(m => m.MentorPrepComponent)
  },
  {
    path: 'mentor/availability',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/mentor/availability/availability.component').then(m => m.MentorAvailabilityComponent)
  },
  {
    path: 'mentor/earnings',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/mentor/earnings/earnings.component').then(m => m.MentorEarningsComponent)
  },
  {
    path: 'mentor/requests',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/mentor/requests/requests.component').then(m => m.MentorRequestsComponent)
  },
  {
    path: 'mentor/requests/:id',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/mentor/requests/request-detail.component').then(m => m.MentorRequestDetailComponent)
  },
  {
    path: 'mentor/mentees',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/mentor/mentees/mentees.component').then(m => m.MentorMenteesComponent)
  },
  {
    path: 'mentor/masterclasses',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/mentor/masterclasses/mentor-masterclasses.component').then(m => m.MentorMasterclassesComponent)
  },
  {
    path: 'mentor/async-reviews',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/member/async-reviews/async-reviews.component').then(m => m.AsyncReviewsComponent)
  },
  {
    path: 'mentor/tasks',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/member/goal-tasks/goal-tasks.component').then(m => m.GoalTasksComponent)
  },
  {
    path: 'mentor/discussions',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/member/discussions/discussions.component').then(m => m.DiscussionsComponent)
  },

  // Masterclasses Domain
  {
    path: 'member/masterclasses',
    redirectTo: 'masterclasses',
    pathMatch: 'full'
  },
  {
    path: 'masterclasses',
    loadComponent: () => import('./presentation/pages/masterclasses/catalog/catalog.component').then(m => m.MasterclassCatalogComponent)
  },
  {
    path: 'masterclasses/player/:id',
    canActivate: [authGuard],
    loadComponent: () => import('./presentation/pages/masterclasses/player/player.component').then(m => m.MasterclassPlayerComponent)
  },
  {
    path: 'masterclasses/:id',
    canActivate: [authGuard],
    loadComponent: () => import('./presentation/pages/masterclasses/player/player.component').then(m => m.MasterclassPlayerComponent)
  },
  {
    path: 'masterclasses/checkout/:id',
    canActivate: [authGuard],
    loadComponent: () => import('./presentation/pages/member/payment/payment.component').then(m => m.PaymentComponent)
  },

  // Admin & Operations Bridge
  {
    path: 'admin/dashboard',
    loadComponent: () => import('./presentation/pages/public/admin-bridge/admin-bridge.component').then(m => m.AdminBridgeComponent)
  },
  {
    path: 'admin/module/:id',
    loadComponent: () => import('./presentation/pages/public/admin-bridge/admin-bridge.component').then(m => m.AdminBridgeComponent)
  },
  {
    path: 'admin/review/:id',
    loadComponent: () => import('./presentation/pages/public/admin-bridge/admin-bridge.component').then(m => m.AdminBridgeComponent)
  },

  // Catch-all
  {
    path: '**',
    redirectTo: ''
  }
];

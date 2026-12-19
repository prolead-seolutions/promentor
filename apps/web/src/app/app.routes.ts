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
    path: 'mentors/:id',
    loadComponent: () => import('./presentation/pages/member/mentor-profile/mentor-profile.component').then(m => m.MentorProfileComponent)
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
  {
    path: 'mentee/onboarding',
    redirectTo: 'onboarding',
    pathMatch: 'full'
  },
  {
    path: 'terms',
    loadComponent: () => import('./presentation/pages/public/legal/legal.component').then(m => m.LegalComponent)
  },
  {
    path: 'terms-of-service',
    redirectTo: 'terms',
    pathMatch: 'full'
  },
  {
    path: 'privacy',
    loadComponent: () => import('./presentation/pages/public/legal/legal.component').then(m => m.LegalComponent)
  },
  {
    path: 'privacy-policy',
    redirectTo: 'privacy',
    pathMatch: 'full'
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

  // Mentee Domain (Protected)
  {
    path: 'mentee',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    redirectTo: 'mentee/dashboard',
    pathMatch: 'full'
  },
  {
    path: 'mentee/dashboard',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/dashboard/dashboard.component').then(m => m.MemberDashboardComponent)
  },
  {
    path: 'mentee/discovery',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/discovery/discovery.component').then(m => m.DiscoveryComponent)
  },
  {
    path: 'mentee/ai-match',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/ai-match/ai-match.component').then(m => m.AiMatchComponent)
  },
  {
    path: 'mentee/mentor-profile',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/mentor-profile/mentor-profile.component').then(m => m.MentorProfileComponent)
  },
  {
    path: 'mentee/mentors/:id',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/mentor-profile/mentor-profile.component').then(m => m.MentorProfileComponent)
  },
  {
    path: 'mentee/booking',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/booking/booking.component').then(m => m.BookingComponent)
  },
  {
    path: 'mentee/payment',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/payment/payment.component').then(m => m.PaymentComponent)
  },
  {
    path: 'mentee/confirmed',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/confirmed/confirmed.component').then(m => m.ConfirmedComponent)
  },
  {
    path: 'mentee/sessions',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/sessions/sessions.component').then(m => m.SessionsComponent)
  },
  {
    path: 'mentee/calendar',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/sessions/sessions.component').then(m => m.SessionsComponent)
  },
  {
    path: 'mentee/session-room',
    canActivate: [authGuard, roleGuard(['mentee', 'mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/session-room/session-room.component').then(m => m.SessionRoomComponent)
  },
  {
    path: 'mentee/session-room/:id',
    canActivate: [authGuard, roleGuard(['mentee', 'mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/session-room/session-room.component').then(m => m.SessionRoomComponent)
  },
  {
    path: 'session-room/:id',
    redirectTo: 'mentee/session-room/:id',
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
    path: 'mentee/review',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/review/review.component').then(m => m.ReviewComponent)
  },
  {
    path: 'mentee/progress',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/progress/progress.component').then(m => m.ProgressComponent)
  },
  {
    path: 'mentee/coach',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/coach/coach.component').then(m => m.CoachComponent)
  },
  {
    path: 'mentee/roadmap',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/roadmap/roadmap.component').then(m => m.RoadmapComponent)
  },
  {
    path: 'mentee/learning',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/learning/learning.component').then(m => m.LearningComponent)
  },
  {
    path: 'mentee/discussions',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/discussions/discussions.component').then(m => m.DiscussionsComponent)
  },
  {
    path: 'mentee/async-reviews',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/async-reviews/async-reviews.component').then(m => m.AsyncReviewsComponent)
  },
  {
    path: 'mentee/tasks',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/goal-tasks/goal-tasks.component').then(m => m.GoalTasksComponent)
  },
  {
    path: 'mentee/messages',
    canActivate: [authGuard, roleGuard(['mentee', 'mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/messages/messages.component').then(m => m.MessagesComponent)
  },
  {
    path: 'mentor/messages',
    canActivate: [authGuard, roleGuard(['mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/messages/messages.component').then(m => m.MessagesComponent)
  },
  {
    path: 'mentee/billing',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/billing/billing.component').then(m => m.BillingComponent)
  },
  {
    path: 'mentee/mentor/:id',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/mentor-profile/mentor-profile.component').then(m => m.MentorProfileComponent)
  },
  {
    path: 'mentee/complete',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/progress/progress.component').then(m => m.ProgressComponent)
  },
  {
    path: 'mentee/payments',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/billing/billing.component').then(m => m.BillingComponent)
  },
  {
    path: 'mentee/notifications',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/notifications/notifications.component').then(m => m.NotificationsComponent)
  },
  {
    path: 'mentee/profile',
    canActivate: [authGuard, roleGuard(['mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/profile/profile.component').then(m => m.ProfileComponent)
  },
  {
    path: 'mentee/trust',
    canActivate: [authGuard, roleGuard(['mentee', 'mentor', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/trust/trust.component').then(m => m.TrustCenterComponent)
  },
  {
    path: 'mentee/enterprise',
    canActivate: [authGuard, roleGuard(['mentor', 'mentee', 'admin'])],
    loadComponent: () => import('./presentation/pages/member/enterprise/enterprise.component').then(m => m.EnterpriseHubComponent)
  },

  // Legacy Member Route Aliases (Redirects to Mentee)
  { path: 'member/dashboard', redirectTo: 'mentee/dashboard', pathMatch: 'full' },
  { path: 'member/discovery', redirectTo: 'mentee/discovery', pathMatch: 'full' },
  { path: 'member/ai-match', redirectTo: 'mentee/ai-match', pathMatch: 'full' },
  { path: 'member/mentor-profile', redirectTo: 'mentee/mentor-profile', pathMatch: 'full' },
  { path: 'member/mentors/:id', redirectTo: 'mentee/mentors/:id', pathMatch: 'full' },
  { path: 'member/booking', redirectTo: 'mentee/booking', pathMatch: 'full' },
  { path: 'member/payment', redirectTo: 'mentee/payment', pathMatch: 'full' },
  { path: 'member/confirmed', redirectTo: 'mentee/confirmed', pathMatch: 'full' },
  { path: 'member/sessions', redirectTo: 'mentee/sessions', pathMatch: 'full' },
  { path: 'member/calendar', redirectTo: 'mentee/calendar', pathMatch: 'full' },
  { path: 'member/session-room', redirectTo: 'mentee/session-room', pathMatch: 'full' },
  { path: 'member/session-room/:id', redirectTo: 'mentee/session-room/:id', pathMatch: 'full' },
  { path: 'member/review', redirectTo: 'mentee/review', pathMatch: 'full' },
  { path: 'member/progress', redirectTo: 'mentee/progress', pathMatch: 'full' },
  { path: 'member/coach', redirectTo: 'mentee/coach', pathMatch: 'full' },
  { path: 'member/roadmap', redirectTo: 'mentee/roadmap', pathMatch: 'full' },
  { path: 'member/learning', redirectTo: 'mentee/learning', pathMatch: 'full' },
  { path: 'member/discussions', redirectTo: 'mentee/discussions', pathMatch: 'full' },
  { path: 'member/async-reviews', redirectTo: 'mentee/async-reviews', pathMatch: 'full' },
  { path: 'member/tasks', redirectTo: 'mentee/tasks', pathMatch: 'full' },
  { path: 'member/messages', redirectTo: 'mentee/messages', pathMatch: 'full' },
  { path: 'member/billing', redirectTo: 'mentee/billing', pathMatch: 'full' },
  { path: 'member/mentor/:id', redirectTo: 'mentee/mentor/:id', pathMatch: 'full' },
  { path: 'member/complete', redirectTo: 'mentee/complete', pathMatch: 'full' },
  { path: 'member/payments', redirectTo: 'mentee/payments', pathMatch: 'full' },
  { path: 'member/notifications', redirectTo: 'mentee/notifications', pathMatch: 'full' },
  { path: 'member/profile', redirectTo: 'mentee/profile', pathMatch: 'full' },
  { path: 'member/trust', redirectTo: 'mentee/trust', pathMatch: 'full' },
  { path: 'member/enterprise', redirectTo: 'mentee/enterprise', pathMatch: 'full' },

  {
    path: 'career-roadmap',
    redirectTo: 'mentee/roadmap',
    pathMatch: 'full'
  },
  {
    path: 'ai-coach',
    redirectTo: 'mentee/coach',
    pathMatch: 'full'
  },
  {
    path: 'learning-hub',
    redirectTo: 'mentee/learning',
    pathMatch: 'full'
  },
  {
    path: 'mentee-dashboard',
    redirectTo: 'mentee/dashboard',
    pathMatch: 'full'
  },
  {
    path: 'member-dashboard',
    redirectTo: 'mentee/dashboard',
    pathMatch: 'full'
  },
  {
    path: 'mentee-sessions',
    redirectTo: 'mentee/sessions',
    pathMatch: 'full'
  },
  {
    path: 'member-sessions',
    redirectTo: 'mentee/sessions',
    pathMatch: 'full'
  },
  {
    path: 'mentee-profile',
    redirectTo: 'mentee/profile',
    pathMatch: 'full'
  },
  {
    path: 'member-profile',
    redirectTo: 'mentee/profile',
    pathMatch: 'full'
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
  {
    path: 'mentor/review-status',
    redirectTo: 'mentor/submitted',
    pathMatch: 'full'
  },
  {
    path: 'mentor/classes',
    redirectTo: 'mentor/masterclasses',
    pathMatch: 'full'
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
    path: 'mentor/plans',
    canActivate: [authGuard, roleGuard(['mentor', 'admin']), mentorApprovalGuard],
    loadComponent: () => import('./presentation/pages/mentor/plans/mentor-plans.component').then(m => m.MentorPlansComponent)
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

  // 404 Catch-all (keeps /admin and all unknown paths off the public origin)
  {
    path: '**',
    loadComponent: () => import('./presentation/pages/public/not-found/not-found.component').then(m => m.NotFoundComponent)
  }
];

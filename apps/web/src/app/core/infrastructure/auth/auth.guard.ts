import { inject } from '@angular/core';
import { Router, CanActivateFn, ActivatedRouteSnapshot, RouterStateSnapshot } from '@angular/router';
import { AppStore } from '@presentation/state/app.store';

/**
 * Ensures the user has an active session token before accessing protected routes.
 * Redirects to /login preserving the return URL if unauthenticated.
 */
export const authGuard: CanActivateFn = (route: ActivatedRouteSnapshot, state: RouterStateSnapshot) => {
  const router = inject(Router);
  let token: string | null = null;
  try {
    token = localStorage.getItem('pm_auth_token');
  } catch {}

  if (!token) {
    return router.createUrlTree(['/login'], { queryParams: { returnUrl: state.url } });
  }
  return true;
};

/**
 * Ensures the authenticated user possesses the required persona role (mentee, mentor, admin).
 */
export const roleGuard = (allowedRoles: string[]): CanActivateFn => {
  return (route: ActivatedRouteSnapshot, state: RouterStateSnapshot) => {
    const router = inject(Router);
    const store = inject(AppStore);
    let token: string | null = null;
    try {
      token = localStorage.getItem('pm_auth_token');
    } catch {}

    if (!token) {
      return router.createUrlTree(['/login'], { queryParams: { returnUrl: state.url } });
    }

    const currentRole = store.currentRole();
    if (!allowedRoles.includes(currentRole)) {
      return router.createUrlTree([currentRole === 'mentor' ? '/mentor/dashboard' : '/mentee/dashboard']);
    }

    return true;
  };
};

/**
 * Ensures that if an authenticated user is a mentor:
 * 1. They have set up their profile dossier (/mentor/profile). If not, redirect to /mentor/profile.
 * 2. They have submitted their accreditation application (/mentor/apply). If not, redirect to /mentor/apply.
 * 3. Their accreditation has been vetted and approved by an admin (isMentorApproved === true).
 *    Until approved, their activities in the platform are strictly limited and attempts to access active mentor workspaces
 *    redirect to the Under-Review status center (/mentor/submitted) with an informative notice.
 * Platform admins bypass this restriction.
 */
export const mentorApprovalGuard: CanActivateFn = (route: ActivatedRouteSnapshot, state: RouterStateSnapshot) => {
  const router = inject(Router);
  const store = inject(AppStore);

  let token: string | null = null;
  try {
    token = localStorage.getItem('pm_auth_token');
  } catch {}

  if (!token) {
    return router.createUrlTree(['/login'], { queryParams: { returnUrl: state.url } });
  }

  const user = store.currentUser();
  // Admins bypass mentor approval requirements
  if (user.role === 'admin' || user.role === 'super_admin' || user.role === 'enterprise_admin') {
    return true;
  }

  // Only enforces for mentors
  if (user.role !== 'mentor') {
    return true;
  }

  // 1. Check if profile dossier is set up (name, title, bio/industry)
  const isProfileComplete = user.profileComplete || (
    user.name &&
    user.name !== 'Platform Member' &&
    user.name !== 'Platform Mentee' &&
    user.title &&
    user.title !== 'Engineering Member' &&
    user.title !== 'Engineering Mentee'
  );

  if (!isProfileComplete) {
    return router.createUrlTree(['/mentor/profile'], {
      queryParams: { setup: 'required', returnUrl: state.url }
    });
  }

  // 2. Check if mentor accreditation is approved by an administrator
  if (!user.isMentorApproved) {
    // If they haven't applied yet, guide to application
    if (user.applicationStatus === 'none' && !user.hasMentorApplication) {
      return router.createUrlTree(['/mentor/apply'], {
        queryParams: { onboarding: 'apply' }
      });
    }
    // Application submitted / pending review: strictly limit activity to under-review screen
    return router.createUrlTree(['/mentor/submitted'], {
      queryParams: { notice: 'pending_approval' }
    });
  }

  return true;
};

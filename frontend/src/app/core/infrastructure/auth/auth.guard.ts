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
      return router.createUrlTree([currentRole === 'mentor' ? '/mentor/dashboard' : '/member/dashboard']);
    }

    return true;
  };
};

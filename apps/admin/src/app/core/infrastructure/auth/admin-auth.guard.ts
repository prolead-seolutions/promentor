import { inject } from '@angular/core';
import { Router, CanActivateFn, ActivatedRouteSnapshot, RouterStateSnapshot } from '@angular/router';

/**
 * Protects administrative backoffice routes from unauthenticated access.
 */
export const adminAuthGuard: CanActivateFn = (route: ActivatedRouteSnapshot, state: RouterStateSnapshot) => {
  const router = inject(Router);
  let token: string | null = null;
  try {
    token = localStorage.getItem('pm_admin_token');
  } catch {}

  if (!token || token.startsWith('pm_mock_') || token.split('.').length !== 3) {
    return router.createUrlTree(['/login'], { queryParams: { returnUrl: state.url } });
  }
  try {
    const payload = JSON.parse(atob(token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')));
    if (payload?.exp && Date.now() >= payload.exp * 1000) {
      localStorage.removeItem('pm_admin_token');
      return router.createUrlTree(['/login'], { queryParams: { returnUrl: state.url } });
    }
  } catch {
    return router.createUrlTree(['/login'], { queryParams: { returnUrl: state.url } });
  }
  return true;
};

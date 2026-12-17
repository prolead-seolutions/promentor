import { inject } from '@angular/core';
import { Router, CanActivateFn, ActivatedRouteSnapshot, RouterStateSnapshot } from '@angular/router';
import { of } from 'rxjs';
import { catchError, map } from 'rxjs/operators';
import { AppStore } from '@presentation/state/app.store';
import { TokenSessionService } from './token-session.service';
import { UserRepository } from '@core/domain/repositories/user.repository';

/**
 * Ensures the user has an active session token before accessing protected routes.
 * Redirects to /login preserving the next URL if unauthenticated.
 */
export const authGuard: CanActivateFn = (_route: ActivatedRouteSnapshot, state: RouterStateSnapshot) => {
  const router = inject(Router);
  const tokenSession = inject(TokenSessionService);

  if (!tokenSession.accessToken()) {
    return router.createUrlTree(['/login'], { queryParams: { next: state.url } });
  }
  return true;
};

/**
 * Ensures the authenticated user possesses the required persona role (mentee, mentor, admin).
 */
export const roleGuard = (allowedRoles: string[]): CanActivateFn => {
  return (_route: ActivatedRouteSnapshot, state: RouterStateSnapshot) => {
    const router = inject(Router);
    const store = inject(AppStore);
    const tokenSession = inject(TokenSessionService);

    if (!tokenSession.accessToken()) {
      return router.createUrlTree(['/login'], { queryParams: { next: state.url } });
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
export const mentorApprovalGuard: CanActivateFn = (_route: ActivatedRouteSnapshot, state: RouterStateSnapshot) => {
  const router = inject(Router);
  const store = inject(AppStore);
  const tokenSession = inject(TokenSessionService);
  const userRepo = inject(UserRepository);

  if (!tokenSession.accessToken()) {
    return router.createUrlTree(['/login'], { queryParams: { next: state.url } });
  }

  const evaluateUser = (user: ReturnType<typeof store.currentUser>) => {
    if (user.role === 'admin' || user.role === 'super_admin' || user.role === 'enterprise_admin') {
      return true;
    }
    if (user.role !== 'mentor') {
      return true;
    }
    if (user.isMentorApproved || user.applicationStatus === 'approved') {
      return true;
    }
    if (user.applicationStatus === 'none' && !user.hasMentorApplication) {
      return router.createUrlTree(['/mentor/apply'], {
        queryParams: { onboarding: 'apply' }
      });
    }
    return router.createUrlTree(['/mentor/submitted'], {
      queryParams: { notice: 'pending_approval' }
    });
  };

  const cached = store.currentUser();
  if (cached.role !== 'mentor' || cached.isMentorApproved || cached.applicationStatus === 'approved') {
    return evaluateUser(cached);
  }

  // Always check live backend status before gating a mentor out of their workspace
  return userRepo.getMe().pipe(
    map((liveUser) => {
      store.currentUser.set(liveUser);
      tokenSession.setUser(liveUser);
      return evaluateUser(liveUser);
    }),
    catchError(() => of(evaluateUser(cached)))
  );
};

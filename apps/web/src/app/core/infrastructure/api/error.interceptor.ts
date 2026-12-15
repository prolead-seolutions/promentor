import { HttpInterceptorFn, HttpRequest, HttpHandlerFn, HttpEvent, HttpErrorResponse } from '@angular/common/http';
import { inject } from '@angular/core';
import { Router } from '@angular/router';
import { Observable, throwError } from 'rxjs';
import { catchError } from 'rxjs/operators';
import { TokenSessionService } from '../auth/token-session.service';

/**
 * Public routes that must never force a redirect to /login on a 401.
 */
const PUBLIC_EXACT_PATHS = new Set<string>([
  '/',
  '/how-it-works',
  '/mentors',
  '/pricing',
  '/login',
  '/signup',
  '/forgot-password',
  '/reset-password',
  '/verify-email',
  '/onboarding',
  '/terms',
  '/terms-of-service',
  '/privacy',
  '/privacy-policy',
  '/kit',
  '/masterclasses',
  '/mentor/welcome',
  '/mentor/apply',
  '/mentor/submitted'
]);

function isPublicPath(path: string): boolean {
  const clean = (path.split('?')[0].split('#')[0] || '/').replace(/\/+$/, '') || '/';
  return PUBLIC_EXACT_PATHS.has(clean);
}

/**
 * Global HTTP Error Interceptor.
 * Catches 401 Unauthorized responses from the API and gracefully redirects to /login.
 */
export const errorInterceptor: HttpInterceptorFn = (req: HttpRequest<unknown>, next: HttpHandlerFn): Observable<HttpEvent<unknown>> => {
  const router = inject(Router);
  const tokenSession = inject(TokenSessionService);

  return next(req).pipe(
    catchError((error: HttpErrorResponse) => {
      switch (error.status) {
        case 401: {
          // Do not redirect if user is on a public page (landing, auth, marketing), handling an OAuth callback, or calling an auth endpoint
          const currentPath = typeof window !== 'undefined' ? window.location.pathname : router.url;
          const onPublicPage = isPublicPath(currentPath);
          const hasOAuthParams = typeof window !== 'undefined' && (window.location.search.includes('code=') || window.location.search.includes('oauth_token='));
          const isAuthEndpoint = req.url.includes('/auth/');
          if (!isAuthEndpoint && !onPublicPage && !hasOAuthParams) {
            tokenSession.clear();
            router.navigate(['/login'], { queryParams: { next: router.url } });
          }
          break;
        }
        case 403:
          console.warn('[HTTP 403] Forbidden access attempt:', req.url);
          break;
        case 429: {
          const retryAfter = error.headers?.get('Retry-After') || '60';
          console.warn(`[HTTP 429] Rate limit exceeded on ${req.url}. Retry after: ${retryAfter}s`);
          break;
        }
        case 503:
          console.warn('[HTTP 503] Service degraded or under maintenance:', req.url);
          break;
      }
      return throwError(() => error);
    })
  );
};

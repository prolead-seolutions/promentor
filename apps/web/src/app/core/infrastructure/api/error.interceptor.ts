import { HttpInterceptorFn, HttpRequest, HttpHandlerFn, HttpEvent, HttpErrorResponse } from '@angular/common/http';
import { inject } from '@angular/core';
import { Router } from '@angular/router';
import { Observable, throwError } from 'rxjs';
import { catchError } from 'rxjs/operators';

/**
 * Global HTTP Error Interceptor.
 * Catches 401 Unauthorized responses from the API and gracefully redirects to /login.
 */
export const errorInterceptor: HttpInterceptorFn = (req: HttpRequest<unknown>, next: HttpHandlerFn): Observable<HttpEvent<unknown>> => {
  const router = inject(Router);

  return next(req).pipe(
    catchError((error: HttpErrorResponse) => {
      switch (error.status) {
        case 401: {
          // Do not redirect if user is already on an auth page, handling an OAuth callback, or calling an auth endpoint
          const currentPath = router.url.split('?')[0];
          const isAuthPage = currentPath === '/login' || currentPath === '/signup' || currentPath === '/forgot-password' || currentPath === '/reset-password';
          const hasOAuthParams = typeof window !== 'undefined' && (window.location.search.includes('code=') || window.location.search.includes('oauth_token='));
          const isAuthEndpoint = req.url.includes('/auth/');
          if (!isAuthEndpoint && !isAuthPage && !hasOAuthParams) {
            try {
              localStorage.removeItem('pm_auth_token');
            } catch {}
            router.navigate(['/login'], { queryParams: { returnUrl: router.url } });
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

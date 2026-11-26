import { HttpInterceptorFn, HttpRequest, HttpHandlerFn, HttpEvent, HttpErrorResponse } from '@angular/common/http';
import { Observable, throwError, from } from 'rxjs';
import { catchError, switchMap } from 'rxjs/operators';
import { environment } from '@env/environment';

let refreshTokenPromise: Promise<string | null> | null = null;

export function resetRefreshStateForTesting(): void {
  refreshTokenPromise = null;
}

function performTokenRefresh(refreshToken: string): Promise<string | null> {
  if (refreshTokenPromise) {
    return refreshTokenPromise;
  }

  refreshTokenPromise = fetch(`${environment.apiUrl}/auth/refresh`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ refresh_token: refreshToken })
  })
    .then(async (res) => {
      if (!res.ok) {
        throw new Error('Refresh token request failed');
      }
      return res.json();
    })
    .then((data: any) => {
      const newToken = data?.token;
      if (newToken) {
        try {
          localStorage.setItem('pm_auth_token', newToken);
          if (data?.refresh_token) {
            localStorage.setItem('pm_refresh_token', data.refresh_token);
          }
        } catch {
          // ignore
        }
        return newToken as string;
      }
      throw new Error('Missing token in refresh response');
    })
    .catch((err) => {
      try {
        localStorage.removeItem('pm_auth_token');
        localStorage.removeItem('pm_refresh_token');
        localStorage.removeItem('pm_auth_user');
      } catch {
        // ignore
      }
      throw err;
    })
    .finally(() => {
      refreshTokenPromise = null;
    });

  return refreshTokenPromise;
}

export const authInterceptor: HttpInterceptorFn = (req: HttpRequest<unknown>, next: HttpHandlerFn): Observable<HttpEvent<unknown>> => {
  let authReq = req;
  try {
    const token = localStorage.getItem('pm_auth_token');
    if (token && !req.headers.has('Authorization')) {
      authReq = req.clone({
        setHeaders: {
          Authorization: `Bearer ${token}`
        }
      });
    }
  } catch {
    // ignore in restricted browser environments
  }

  return next(authReq).pipe(
    catchError((error: HttpErrorResponse) => {
      if (error.status === 401) {
        console.warn('[AuthInterceptor] 401 Unauthorized detected on:', req.url);

        // Do not attempt refresh on auth endpoints (login, refresh, register)
        if (!req.url.includes('/auth/')) {
          const refreshToken = localStorage.getItem('pm_refresh_token');
          if (refreshToken) {
            return from(performTokenRefresh(refreshToken)).pipe(
              switchMap((newToken: string | null) => {
                if (newToken) {
                  const retriedReq = req.clone({
                    setHeaders: {
                      Authorization: `Bearer ${newToken}`
                    }
                  });
                  return next(retriedReq);
                }
                return throwError(() => error);
              }),
              catchError(() => throwError(() => error))
            );
          }
        }
      }
      return throwError(() => error);
    })
  );
};

import { HttpInterceptorFn, HttpRequest, HttpHandlerFn, HttpEvent, HttpErrorResponse } from '@angular/common/http';
import { inject } from '@angular/core';
import { Observable, throwError, from } from 'rxjs';
import { catchError, switchMap } from 'rxjs/operators';
import { environment } from '@env/environment';
import { TokenSessionService } from '../auth/token-session.service';

let refreshTokenPromise: Promise<string | null> | null = null;

export function resetRefreshStateForTesting(): void {
  refreshTokenPromise = null;
}

function performCookieTokenRefresh(tokenSession: TokenSessionService): Promise<string | null> {
  if (refreshTokenPromise) {
    return refreshTokenPromise;
  }

  refreshTokenPromise = fetch(`${environment.apiUrl}/auth/refresh`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: '{}'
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
        tokenSession.setAccessToken(newToken);
        return newToken as string;
      }
      throw new Error('Missing token in refresh response');
    })
    .catch((err) => {
      tokenSession.clear();
      throw err;
    })
    .finally(() => {
      refreshTokenPromise = null;
    });

  return refreshTokenPromise;
}

export const authInterceptor: HttpInterceptorFn = (req: HttpRequest<unknown>, next: HttpHandlerFn): Observable<HttpEvent<unknown>> => {
  const tokenSession = inject(TokenSessionService);
  let authReq = req.clone({ withCredentials: true });
  const token = tokenSession.accessToken();
  if (token && !req.headers.has('Authorization')) {
    authReq = authReq.clone({
      setHeaders: {
        Authorization: `Bearer ${token}`
      }
    });
  }

  return next(authReq).pipe(
    catchError((error: HttpErrorResponse) => {
      if (error.status === 401 && !req.url.includes('/auth/')) {
        return from(performCookieTokenRefresh(tokenSession)).pipe(
          switchMap((newToken: string | null) => {
            if (newToken) {
              const retriedReq = req.clone({
                withCredentials: true,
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
      return throwError(() => error);
    })
  );
};

import { HttpRequest, HttpHandlerFn, HttpResponse, HttpErrorResponse } from '@angular/common/http';
import { of, throwError, firstValueFrom } from 'rxjs';
import { authInterceptor, resetRefreshStateForTesting } from './auth.interceptor';

describe('authInterceptor', () => {
  beforeEach(() => {
    resetRefreshStateForTesting();
    localStorage.clear();
    vi.restoreAllMocks();
  });

  afterEach(() => {
    resetRefreshStateForTesting();
    localStorage.clear();
    vi.restoreAllMocks();
  });

  it('should attach Bearer token to request headers if present in localStorage', async () => {
    localStorage.setItem('pm_auth_token', 'token-abc');

    const req = new HttpRequest('GET', '/api/v1/users/me');
    let capturedHeader = '';
    const next: HttpHandlerFn = (modifiedReq) => {
      capturedHeader = modifiedReq.headers.get('Authorization') || '';
      return of(new HttpResponse({ status: 200 }));
    };

    await firstValueFrom(authInterceptor(req, next));
    expect(capturedHeader).toBe('Bearer token-abc');
  });

  it('should not attach Bearer token if not present in localStorage', async () => {
    const req = new HttpRequest('GET', '/api/v1/public/mentors');
    let hasAuth = false;
    const next: HttpHandlerFn = (modifiedReq) => {
      hasAuth = modifiedReq.headers.has('Authorization');
      return of(new HttpResponse({ status: 200 }));
    };

    await firstValueFrom(authInterceptor(req, next));
    expect(hasAuth).toBe(false);
  });

  it('should refresh token on 401 response and retry request', async () => {
    localStorage.setItem('pm_auth_token', 'expired-token');
    localStorage.setItem('pm_refresh_token', 'valid-refresh-token');

    let requestCount = 0;
    let retriedAuthHeader = '';
    const req = new HttpRequest('GET', '/api/v1/sessions/my');

    // Mock fetch for token refresh
    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ token: 'refreshed-access-token', refresh_token: 'new-refresh-token' })
    } as any);

    const next: HttpHandlerFn = (incomingReq) => {
      requestCount++;
      if (requestCount === 1) {
        return throwError(() => new HttpErrorResponse({ status: 401, statusText: 'Unauthorized' }));
      }
      retriedAuthHeader = incomingReq.headers.get('Authorization') || '';
      return of(new HttpResponse({ status: 200, body: { success: true } }));
    };

    const res: any = await firstValueFrom(authInterceptor(req, next));
    expect(res.status).toBe(200);
    expect(retriedAuthHeader).toBe('Bearer refreshed-access-token');
    expect(localStorage.getItem('pm_auth_token')).toBe('refreshed-access-token');
    expect(localStorage.getItem('pm_refresh_token')).toBe('new-refresh-token');
  });

  it('should deduplicate simultaneous 401 refreshes to a single network call', async () => {
    localStorage.setItem('pm_auth_token', 'expired-token');
    localStorage.setItem('pm_refresh_token', 'shared-refresh-token');

    const req1 = new HttpRequest('GET', '/api/v1/users/me');
    const req2 = new HttpRequest('GET', '/api/v1/notifications');

    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ token: 'shared-refreshed-token', refresh_token: 'new-shared-refresh-token' })
    } as any);
    globalThis.fetch = fetchMock;

    let req1Attempts = 0;
    let req2Attempts = 0;

    const next1: HttpHandlerFn = (incoming) => {
      req1Attempts++;
      if (req1Attempts === 1) {
        return throwError(() => new HttpErrorResponse({ status: 401 }));
      }
      return of(new HttpResponse({ status: 200, body: { user: 'ok' } }));
    };

    const next2: HttpHandlerFn = (incoming) => {
      req2Attempts++;
      if (req2Attempts === 1) {
        return throwError(() => new HttpErrorResponse({ status: 401 }));
      }
      return of(new HttpResponse({ status: 200, body: { notifs: [] } }));
    };

    const [res1, res2]: any = await Promise.all([
      firstValueFrom(authInterceptor(req1, next1)),
      firstValueFrom(authInterceptor(req2, next2))
    ]);

    expect(res1.status).toBe(200);
    expect(res2.status).toBe(200);
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(localStorage.getItem('pm_auth_token')).toBe('shared-refreshed-token');
  });

  it('should clear tokens if refresh fails on 401', async () => {
    localStorage.setItem('pm_auth_token', 'bad-token');
    localStorage.setItem('pm_refresh_token', 'bad-refresh-token');

    const req = new HttpRequest('GET', '/api/v1/sessions/my');

    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: false,
      status: 401
    } as any);

    const next: HttpHandlerFn = () => {
      return throwError(() => new HttpErrorResponse({ status: 401 }));
    };

    try {
      await firstValueFrom(authInterceptor(req, next));
      expect.unreachable();
    } catch (err: any) {
      expect(err.status).toBe(401);
      expect(localStorage.getItem('pm_auth_token')).toBeNull();
      expect(localStorage.getItem('pm_refresh_token')).toBeNull();
    }
  });
});

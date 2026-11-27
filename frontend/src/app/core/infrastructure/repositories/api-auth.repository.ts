import { Injectable, inject } from '@angular/core';
import { Observable, of, tap, map, switchMap, catchError } from 'rxjs';
import { AuthRepository } from '../../domain/repositories/auth.repository';
import { User, UserRole } from '../../domain/models/user.model';
import {
  LoginCredentials,
  RegisterPayload,
  AuthSession,
  AuthResponse,
  MFASetupResponse,
  PasskeyChallengeResponse,
  ForgotPasswordRequest,
  ResetPasswordRequest,
  ChangePasswordRequest
} from '../../domain/models/auth.model';
import { ApiClient } from '../api/api-client.service';

const AUTH_STORAGE_KEY = 'pm_auth_user';
const TOKEN_STORAGE_KEY = 'pm_auth_token';
const REFRESH_TOKEN_STORAGE_KEY = 'pm_refresh_token';

const DEFAULT_USER: User = {
  id: '',
  name: 'Platform Member',
  email: 'member@promentor.io',
  role: 'mentee',
  title: 'Engineering Member',
  company: 'ProMentor',
  avatarUrl: '/images/avatars/default.svg',
  goals: [],
  joinedAt: '2026-10-18'
};

@Injectable({ providedIn: 'root' })
export class ApiAuthRepository extends AuthRepository {
  private readonly api = inject(ApiClient);
  private currentUser: User = this.loadStoredUser() || DEFAULT_USER;

  login(credentials: LoginCredentials): Observable<AuthSession> {
    return this.api.post<any>('/auth/login', {
      email: credentials.email,
      password: credentials.password
    }).pipe(
      map((res: any) => {
        const u = res.user as any;
        const prof = res.profile as any;
        let displayName = '';
        if (prof?.first_name) {
          displayName = `${prof.first_name} ${prof.last_name || ''}`.trim();
        } else if (u?.first_name) {
          displayName = `${u.first_name} ${u.last_name || ''}`.trim();
        } else if (u?.name) {
          displayName = u.name;
        } else {
          displayName = credentials.email.split('@')[0];
        }

        const user: User = {
          id: u?.id || 'usr_' + Date.now(),
          name: displayName,
          email: u?.email || credentials.email,
          role: (u?.role as UserRole) || credentials.role || 'mentee',
          title: prof?.experience_level || 'Platform Engineer',
          company: prof?.industry || 'Tech Enterprise',
          avatarUrl: prof?.avatar_url || '/images/avatars/default.svg',
          goals: ['Scale to Staff Architect'],
          joinedAt: u?.created_at ? u.created_at.split('T')[0] : '2026-10-17',
          isMentorApproved: prof?.is_mentor_approved ?? u?.is_mentor_approved ?? false,
          profileComplete: (prof?.profile_completeness ?? 0) >= 50 || u?.profile_complete || false,
          hasMentorApplication: u?.has_mentor_application ?? false,
          applicationStatus: u?.application_status || (prof?.is_mentor_approved ? 'approved' : 'none')
        };
        const token = res.token || '';
        const refreshToken = res.refresh_token || res.refreshToken || '';
        this.saveAuth(user, token, refreshToken);
        return { user, token };
      })
    );
  }

  register(payload: RegisterPayload): Observable<AuthSession> {
    const names = (payload.name || '').trim().split(' ');
    const firstName = names[0] || 'Member';
    const lastName = names.slice(1).join(' ') || 'User';

    return this.api.post<any>('/auth/register', {
      first_name: firstName,
      last_name: lastName,
      email: payload.email,
      password: payload.password || 'ProMentorPassword123!',
      role: payload.role || 'mentee'
    }).pipe(
      switchMap(() => this.login({
        email: payload.email,
        password: payload.password || 'ProMentorPassword123!',
        role: payload.role || 'mentee'
      }))
    );
  }

  getCurrentUser(): Observable<User | null> {
    return of(this.currentUser);
  }

  logout(): Observable<void> {
    try {
      localStorage.removeItem(AUTH_STORAGE_KEY);
      localStorage.removeItem(TOKEN_STORAGE_KEY);
      localStorage.removeItem(REFRESH_TOKEN_STORAGE_KEY);
    } catch {
      // ignore
    }
    this.currentUser = DEFAULT_USER;
    return this.api.post<void>('/auth/logout', {});
  }

  refreshToken(refreshToken: string): Observable<AuthResponse> {
    return this.api.post<AuthResponse>('/auth/refresh', { refresh_token: refreshToken }).pipe(
      tap((res) => {
        if (res.token) {
          try {
            localStorage.setItem(TOKEN_STORAGE_KEY, res.token);
            const refToken = res.refreshToken || res.refresh_token;
            if (refToken) {
              localStorage.setItem(REFRESH_TOKEN_STORAGE_KEY, refToken);
            }
          } catch {
            // ignore
          }
        }
      })
    );
  }

  switchRole(role: UserRole): Observable<User> {
    return this.api.post<any>('/auth/switch-role', { role }).pipe(
      map(res => {
        if (res?.token) {
          try {
            localStorage.setItem(TOKEN_STORAGE_KEY, res.token);
          } catch {}
        }
        if (res?.refresh_token) {
          try {
            localStorage.setItem(REFRESH_TOKEN_STORAGE_KEY, res.refresh_token);
          } catch {}
        }
        this.currentUser = {
          ...this.currentUser,
          ...res?.user,
          role: res?.user?.role || role
        };
        try {
          localStorage.setItem(AUTH_STORAGE_KEY, JSON.stringify(this.currentUser));
        } catch {}
        return this.currentUser!;
      }),
      catchError(() => {
        this.currentUser = {
          ...this.currentUser,
          role
        };
        try {
          localStorage.setItem(AUTH_STORAGE_KEY, JSON.stringify(this.currentUser));
        } catch {}
        return of(this.currentUser!);
      })
    );
  }

  setupMFA(): Observable<MFASetupResponse> {
    return this.api.post<MFASetupResponse>('/auth/mfa/setup', {});
  }

  verifyMFA(code: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>('/auth/mfa/verify', { code });
  }

  getPasskeyLoginChallenge(): Observable<PasskeyChallengeResponse> {
    return this.api.post<PasskeyChallengeResponse>('/auth/passkey/login-challenge', {});
  }

  verifyPasskeyLogin(credential: any): Observable<AuthSession> {
    return this.api.post<AuthSession>('/auth/passkey/login', credential);
  }

  getPasskeyRegisterChallenge(): Observable<PasskeyChallengeResponse> {
    return this.api.post<PasskeyChallengeResponse>('/auth/passkey/register-challenge', {});
  }

  verifyPasskeyRegister(credential: any): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>('/auth/passkey/register', credential);
  }

  loginWithOAuth(provider: string, payload: { email: string; oauth_id?: string; first_name?: string; last_name?: string; role?: string }): Observable<AuthSession> {
    const oauthId = payload.oauth_id || 'oauth_' + Math.abs(this.hashCode(payload.email));
    const names = (payload.first_name || '').trim().split(' ');
    const fName = names[0] || (payload.email.split('@')[0]);
    const lName = payload.last_name || (names.slice(1).join(' ') || 'User');

    return this.api.post<any>(`/auth/oauth/${provider}`, {
      provider,
      oauth_id: oauthId,
      email: payload.email,
      first_name: fName,
      last_name: lName,
      role: payload.role || 'mentee'
    }).pipe(
      map((res: any) => {
        const u = res.user as any;
        const prof = res.profile as any;
        let displayName = '';
        if (prof?.first_name) {
          displayName = `${prof.first_name} ${prof.last_name || ''}`.trim();
        } else if (u?.first_name) {
          displayName = `${u.first_name} ${u.last_name || ''}`.trim();
        } else if (u?.name) {
          displayName = u.name;
        } else {
          displayName = payload.email.split('@')[0];
        }

        const user: User = {
          id: u?.id || 'usr_' + Date.now(),
          name: displayName,
          email: u?.email || payload.email,
          role: (u?.role as UserRole) || (payload.role as UserRole) || 'mentee',
          title: prof?.experience_level || 'Platform Engineer',
          company: prof?.industry || 'Tech Enterprise',
          avatarUrl: prof?.avatar_url || '/images/avatars/default.svg',
          goals: ['Scale to Staff Architect'],
          joinedAt: u?.created_at ? u.created_at.split('T')[0] : '2026-10-19'
        };
        const token = res.token || '';
        this.saveAuth(user, token);
        return { user, token };
      })
    );
  }

  resendVerificationEmail(email: string): Observable<{ message: string }> {
    return this.api.post<{ message: string }>('/auth/resend-verification', { email });
  }

  forgotPassword(req: ForgotPasswordRequest): Observable<{ message: string; reset_token?: string }> {
    return this.api.post<{ message: string; reset_token?: string }>('/auth/forgot-password', req);
  }

  resetPassword(req: ResetPasswordRequest): Observable<{ message: string }> {
    return this.api.post<{ message: string }>('/auth/reset-password', {
      token: req.token,
      new_password: req.newPassword
    });
  }

  changePassword(req: ChangePasswordRequest): Observable<{ message: string }> {
    return this.api.post<{ message: string }>('/auth/change-password', req);
  }

  verifyEmail(token: string): Observable<{ message: string }> {
    return this.api.post<{ message: string }>('/auth/verify-email', { token });
  }

  sendVerificationEmail(): Observable<{ message: string }> {
    return this.api.post<{ message: string }>('/auth/send-verification', {});
  }

  deleteAccount(): Observable<void> {
    return this.api.delete<void>('/auth/me');
  }

  private hashCode(str: string): number {
    let hash = 0;
    for (let i = 0; i < str.length; i++) {
      hash = ((hash << 5) - hash) + str.charCodeAt(i);
      hash |= 0;
    }
    return hash;
  }

  private saveAuth(user: User, token: string, refreshToken?: string): void {
    this.currentUser = user;
    try {
      localStorage.setItem(AUTH_STORAGE_KEY, JSON.stringify(user));
      if (token) localStorage.setItem(TOKEN_STORAGE_KEY, token);
      if (refreshToken) localStorage.setItem(REFRESH_TOKEN_STORAGE_KEY, refreshToken);
    } catch {
      // ignore
    }
  }

  private loadStoredUser(): User | null {
    try {
      const raw = localStorage.getItem(AUTH_STORAGE_KEY);
      return raw ? JSON.parse(raw) : null;
    } catch {
      return null;
    }
  }
}

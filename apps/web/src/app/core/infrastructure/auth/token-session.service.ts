import { Injectable, signal, computed } from '@angular/core';
import { User } from '../../domain/models/user.model';
import { environment } from '@env/environment';

/**
 * Holds the short-lived access token and active user purely in memory.
 * Refresh tokens live exclusively in an HttpOnly; SameSite=Lax cookie
 * managed by the backend auth endpoints — never in localStorage.
 */
@Injectable({ providedIn: 'root' })
export class TokenSessionService {
  private readonly _accessToken = signal<string | null>(null);
  private readonly _user = signal<User | null>(null);

  readonly accessToken = this._accessToken.asReadonly();
  readonly user = this._user.asReadonly();
  readonly isAuthenticated = computed<boolean>(() => !!this._accessToken() && !!this._user());

  constructor() {
    this.purgeLegacyStorage();
  }

  setSession(token: string, user: User | null): void {
    this._accessToken.set(token || null);
    this._user.set(user);
    this.purgeLegacyStorage();
  }

  setAccessToken(token: string | null): void {
    this._accessToken.set(token);
  }

  setUser(user: User | null): void {
    this._user.set(user);
  }

  clear(): void {
    this._accessToken.set(null);
    this._user.set(null);
    this.purgeLegacyStorage();
  }

  /**
   * Attempts a silent token refresh using the HttpOnly refresh cookie on app boot.
   * Resolves cleanly to false for anonymous visitors.
   */
  async restoreSession(): Promise<boolean> {
    if (typeof fetch === 'undefined') {
      return false;
    }
    try {
      const res = await fetch(`${environment.apiUrl}/auth/refresh`, {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
        body: '{}'
      });
      if (!res.ok) {
        this.clear();
        return false;
      }
      const data: any = await res.json();
      const token = data?.token || '';
      if (!token) {
        this.clear();
        return false;
      }
      this._accessToken.set(token);

      if (data?.user) {
        const u = data.user;
        const prof = data.profile;
        const displayName = prof?.first_name
          ? `${prof.first_name} ${prof.last_name || ''}`.trim()
          : u?.name || (u?.email ? String(u.email).split('@')[0] : 'Member');
        this._user.set({
          id: u.id || '',
          name: displayName,
          email: u.email || '',
          role: u.role || 'mentee',
          title: prof?.experience_level || 'Platform Engineer',
          company: prof?.industry || '',
          avatarUrl: prof?.avatar_url || '/images/avatars/default.svg',
          goals: [],
          joinedAt: u.created_at ? String(u.created_at).split('T')[0] : '',
          isMentorApproved: prof?.is_mentor_approved ?? u.is_mentor_approved ?? false,
          profileComplete: (prof?.profile_completeness ?? 0) >= 50 || u.profile_complete || false,
          hasMentorApplication: u.has_mentor_application ?? false,
          applicationStatus: u.application_status || (prof?.is_mentor_approved ? 'approved' : 'none')
        });
      }
      return true;
    } catch {
      this.clear();
      return false;
    }
  }

  private purgeLegacyStorage(): void {
    try {
      if (typeof localStorage !== 'undefined') {
        localStorage.removeItem('pm_auth_token');
        localStorage.removeItem('pm_refresh_token');
        localStorage.removeItem('pm_auth_user');
      }
    } catch {
      // ignore
    }
  }
}

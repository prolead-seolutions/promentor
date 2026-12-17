import { Component, OnInit, inject, signal } from '@angular/core';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { HttpClient } from '@angular/common/http';
import { LoginUseCase } from '@core/usecases/auth/auth.usecases';
import { AuthRepository } from '@core/domain/repositories/auth.repository';
import { AppStore } from '@presentation/state/app.store';
import { TokenSessionService } from '@core/infrastructure/auth/token-session.service';
import { UserRole } from '@core/domain/models/user.model';
import { environment } from '../../../../../../environments/environment';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './login.component.html',
  styleUrl: './login.component.scss'
})
export class LoginComponent implements OnInit {
  private readonly loginUseCase = inject(LoginUseCase);
  private readonly authRepo = inject(AuthRepository);
  private readonly store = inject(AppStore);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);
  private readonly http = inject(HttpClient);
  private readonly tokenSession = inject(TokenSessionService);

  email: string = '';
  password: string = '';
  rememberMe: boolean = true;
  showPassword = signal<boolean>(false);
  selectedRole: UserRole = 'mentee';
  passkeyLoading = signal<boolean>(false);
  isLoading = signal<boolean>(false);
  errorMessage = signal<string | null>(null);
  googleLoading = signal<boolean>(false);
  resendingVerification = signal<boolean>(false);
  resendNotice = signal<string | null>(null);

  ngOnInit(): void {
    const urlParams = typeof window !== 'undefined' ? new URLSearchParams(window.location.search) : null;
    const q = this.route.snapshot.queryParams;
    const errParam = q['error'] || urlParams?.get('error');
    const codeParam = q['code'] || urlParams?.get('code');
    const redirectParam = q['next'] || q['returnUrl'] || q['redirect'] || urlParams?.get('next') || urlParams?.get('returnUrl') || urlParams?.get('redirect') || undefined;
    const oauthTokParam = q['oauth_token'] || urlParams?.get('oauth_token');
    const impTokParam = q['impersonate_token'] || urlParams?.get('impersonate_token');

    if (errParam) {
      const raw = decodeURIComponent(errParam);
      if (raw.toLowerCase().includes('env') || raw.toLowerCase().includes('secret') || raw.toLowerCase().includes('client_id')) {
        this.errorMessage.set('Social sign-in is currently unavailable. Please sign in with your password.');
      } else {
        this.errorMessage.set(raw);
      }
    }
    if (codeParam) {
      this.googleLoading.set(true);
      this.http.post<any>(`${environment.apiUrl}/auth/oauth/exchange`, { code: codeParam }).subscribe({
        next: (rawResp) => {
          this.googleLoading.set(false);
          const resp = rawResp?.data ?? rawResp;
          if (resp && resp.token) {
            if (resp.user) {
              const u = resp.user;
              const prof = resp.profile;
              let displayName = '';
              if (prof?.first_name) {
                displayName = `${prof.first_name} ${prof.last_name || ''}`.trim();
              } else if (u?.first_name) {
                displayName = `${u.first_name} ${u.last_name || ''}`.trim();
              } else if (u?.name) {
                displayName = u.name;
              } else {
                displayName = u.email ? u.email.split('@')[0] : 'Platform Mentee';
              }

              const userObj = {
                id: u.id,
                name: displayName,
                email: u.email,
                role: u.role || 'mentee',
                title: prof?.experience_level || 'Platform Mentee',
                company: prof?.industry || 'Tech Enterprise',
                avatarUrl: prof?.avatar_url || '/images/avatars/default.svg',
                goals: [],
                joinedAt: u.created_at ? u.created_at.split('T')[0] : '2026-10-18',
                isMentorApproved: prof?.is_mentor_approved ?? u?.is_mentor_approved ?? false,
                profileComplete: (prof?.profile_completeness ?? 0) >= 50 || u?.profile_complete || false,
                hasMentorApplication: u?.has_mentor_application ?? false,
                applicationStatus: u?.application_status || (prof?.is_mentor_approved ? 'approved' : 'none')
              };
              this.tokenSession.setSession(resp.token, userObj);
              this.store.currentUser.set(userObj);
              this.navigateToRolePortal(userObj, redirectParam);
            } else {
              this.tokenSession.setAccessToken(resp.token);
            }
          }
        },
        error: () => {
          this.googleLoading.set(false);
          this.errorMessage.set('Social sign-in verification failed. Please try signing in again.');
        }
      });
    } else if (oauthTokParam || impTokParam) {
      const tok = impTokParam || oauthTokParam;
      this.tokenSession.setAccessToken(tok);
      this.http.get<any>(`${environment.apiUrl}/users/me`).subscribe({
        next: (rawUser) => {
          const u = rawUser?.data ?? rawUser;
          if (u) {
            const userObj = {
              id: u.id,
              name: `${u.first_name || ''} ${u.last_name || ''}`.trim() || u.name || u.email,
              email: u.email,
              role: u.role || 'mentee',
              title: u.experience_level || 'Platform Mentee',
              company: u.industry || 'ProMentor',
              avatarUrl: u.avatar_url || '/images/avatars/default.svg',
              goals: [],
              joinedAt: u.created_at ? u.created_at.split('T')[0] : '2026-10-18',
              isMentorApproved: u.is_mentor_approved ?? false,
              profileComplete: u.profile_complete ?? false,
              hasMentorApplication: u.has_mentor_application ?? false,
              applicationStatus: u.application_status || (u.is_mentor_approved ? 'approved' : 'none')
            };
            this.tokenSession.setSession(tok, userObj);
            this.store.currentUser.set(userObj);
            this.navigateToRolePortal(userObj, redirectParam);
          }
        },
        error: () => {
          const target = redirectParam || '/mentee/dashboard';
          this.router.navigateByUrl(target);
        }
      });
    }
  }

  togglePassword(): void {
    this.showPassword.update(v => !v);
  }

  continueWithGoogle(): void {
    this.errorMessage.set(null);
    this.googleLoading.set(true);

    this.http.get<any>(`${environment.apiUrl}/auth/oauth/google/config`).subscribe({
      next: (rawCfg) => {
        this.googleLoading.set(false);
        const cfg = rawCfg?.data ?? rawCfg;
        if (!cfg?.client_id) {
          this.errorMessage.set(
            'Google Sign-In is currently unavailable. Please sign in with your email and password below.'
          );
          return;
        }
        // Redirect browser directly to Google OAuth authorization endpoint
        window.location.href = `${environment.apiUrl}/auth/oauth/google?role=${this.selectedRole}`;
      },
      error: () => {
        this.googleLoading.set(false);
        this.errorMessage.set('Google Sign-In is currently unavailable. Please sign in with your email and password below.');
      }
    });
  }

  loginWithPasskey(): void {
    this.passkeyLoading.set(true);

    this.authRepo.getPasskeyLoginChallenge().subscribe({
      next: async (challengeResp) => {
        try {
          if (!navigator.credentials || !navigator.credentials.get) {
            this.passkeyLoading.set(false);
            this.executeLogin();
            return;
          }

          const rawChallenge = challengeResp.challenge || 'promentor_challenge';
          const challengeBuf = new TextEncoder().encode(rawChallenge);

          const assertion = await navigator.credentials.get({
            publicKey: {
              challenge: challengeBuf,
              rpId: window.location.hostname,
              userVerification: 'preferred',
              timeout: 60000
            }
          }) as PublicKeyCredential;

          if (assertion) {
            const rawId = btoa(String.fromCharCode(...new Uint8Array(assertion.rawId)));
            const resp = assertion.response as AuthenticatorAssertionResponse;
            const clientDataJSON = btoa(String.fromCharCode(...new Uint8Array(resp.clientDataJSON)));
            const authenticatorData = btoa(String.fromCharCode(...new Uint8Array(resp.authenticatorData)));
            const signature = btoa(String.fromCharCode(...new Uint8Array(resp.signature)));

            this.authRepo.verifyPasskeyLogin({
              id: assertion.id,
              rawId,
              type: assertion.type,
              response: {
                clientDataJSON,
                authenticatorData,
                signature
              }
            }).subscribe({
              next: (session) => {
                this.passkeyLoading.set(false);
                this.store.currentUser.set(session.user);
                this.navigateToRolePortal(session.user);
              },
              error: () => {
                this.passkeyLoading.set(false);
                this.executeLogin();
              }
            });
          } else {
            this.passkeyLoading.set(false);
            this.executeLogin();
          }
        } catch {
          this.passkeyLoading.set(false);
          this.executeLogin();
        }
      },
      error: () => {
        this.passkeyLoading.set(false);
        this.executeLogin();
      }
    });
  }

  resendVerification(): void {
    const trimmed = this.email.trim().toLowerCase();
    if (!trimmed || !trimmed.includes('@')) {
      this.errorMessage.set('Enter your email address above first to resend the verification link.');
      return;
    }
    this.resendingVerification.set(true);
    this.resendNotice.set(null);
    this.authRepo.resendVerificationEmail(trimmed).subscribe({
      next: () => {
        this.resendingVerification.set(false);
        this.resendNotice.set(`If an unverified account exists for ${trimmed}, a new verification link has been sent.`);
      },
      error: () => {
        this.resendingVerification.set(false);
        this.resendNotice.set(`If an unverified account exists for ${trimmed}, a new verification link has been sent.`);
      }
    });
  }

  onSubmit(event: Event): void {
    event.preventDefault();
    this.executeLogin();
  }

  private executeLogin(): void {
    this.isLoading.set(true);
    this.errorMessage.set(null);

    this.loginUseCase.execute({ email: this.email, password: this.password, role: this.selectedRole }).subscribe({
      next: (session) => {
        this.isLoading.set(false);
        this.store.currentUser.set(session.user);
        const returnUrl =
          this.route.snapshot.queryParams['next'] ||
          this.route.snapshot.queryParams['returnUrl'] ||
          this.route.snapshot.queryParams['redirect'];
        this.navigateToRolePortal(session.user, returnUrl);
      },
      error: (err) => {
        this.isLoading.set(false);
        this.errorMessage.set(err.error?.error || 'Invalid email or password. Please try again.');
      }
    });
  }

  private navigateToRolePortal(user: any, redirectUrl?: string): void {
    if (redirectUrl) {
      this.router.navigateByUrl(redirectUrl);
      return;
    }
    const role = user?.role || this.selectedRole;
    if (role === 'mentor') {
      const isComplete = user.profileComplete || (
        user.name &&
        user.name !== 'Platform Member' &&
        user.name !== 'Platform Mentee' &&
        user.title &&
        user.title !== 'Engineering Member' &&
        user.title !== 'Engineering Mentee'
      );
      if (!isComplete) {
        this.router.navigate(['/mentor/profile'], { queryParams: { onboarding: 'setup' } });
      } else if (!user.isMentorApproved) {
        if (user.applicationStatus === 'none' && !user.hasMentorApplication) {
          this.router.navigate(['/mentor/apply']);
        } else {
          this.router.navigate(['/mentor/submitted']);
        }
      } else {
        this.router.navigate(['/mentor/dashboard']);
      }
    } else if (role === 'admin' || role === 'super_admin' || role === 'enterprise_admin') {
      this.router.navigate(['/mentee/dashboard']);
    } else {
      this.router.navigate(['/mentee/dashboard']);
    }
  }
}


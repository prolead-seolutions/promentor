import { Component, OnInit, inject, signal } from '@angular/core';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { HttpClient } from '@angular/common/http';
import { LoginUseCase } from '@core/usecases/auth/auth.usecases';
import { AuthRepository } from '@core/domain/repositories/auth.repository';
import { AppStore } from '@presentation/state/app.store';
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

  email: string = 'jordan@northstar.com';
  password: string = '••••••••••••';
  rememberMe: boolean = true;
  showPassword = signal<boolean>(false);
  selectedRole: UserRole = 'mentee';
  passkeyLoading = signal<boolean>(false);
  isLoading = signal<boolean>(false);
  errorMessage = signal<string | null>(null);
  googleLoading = signal<boolean>(false);

  ngOnInit(): void {
    const q = this.route.snapshot.queryParams;
    if (q['error']) {
      const raw = decodeURIComponent(q['error']);
      if (raw.toLowerCase().includes('env') || raw.toLowerCase().includes('secret') || raw.toLowerCase().includes('client_id')) {
        this.errorMessage.set('Social sign-in is currently unavailable. Please sign in with your password.');
      } else {
        this.errorMessage.set(raw);
      }
    }
    if (q['code']) {
      this.googleLoading.set(true);
      this.http.post<any>(`${environment.apiUrl}/auth/oauth/exchange`, { code: q['code'] }).subscribe({
        next: (resp) => {
          this.googleLoading.set(false);
          if (resp && resp.token) {
            localStorage.setItem('pm_auth_token', resp.token);
            const refToken = resp.refresh_token || resp.refreshToken;
            if (refToken) {
              localStorage.setItem('pm_refresh_token', refToken);
            }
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
                displayName = u.email ? u.email.split('@')[0] : 'Platform Member';
              }

              const userObj = {
                id: u.id,
                name: displayName,
                email: u.email,
                role: u.role || 'mentee',
                title: prof?.experience_level || 'Platform Member',
                company: prof?.industry || 'Tech Enterprise',
                avatarUrl: prof?.avatar_url || '/images/avatars/default.svg',
                goals: [],
                joinedAt: u.created_at ? u.created_at.split('T')[0] : '2026-10-18'
              };
              localStorage.setItem('pm_auth_user', JSON.stringify(userObj));
              this.store.currentUser.set(userObj);
              const target = q['redirect'] || (userObj.role === 'mentor' ? '/mentor/dashboard' : '/member/dashboard');
              this.router.navigateByUrl(target);
            }
          }
        },
        error: () => {
          this.googleLoading.set(false);
          this.errorMessage.set('Social sign-in verification failed. Please try signing in again.');
        }
      });
    } else if (q['oauth_token'] || q['impersonate_token']) {
      const tok = q['impersonate_token'] || q['oauth_token'];
      localStorage.setItem('pm_auth_token', tok);
      if (q['refresh_token']) {
        localStorage.setItem('pm_refresh_token', q['refresh_token']);
      }
      this.http.get<any>(`${environment.apiUrl}/users/me`).subscribe({
        next: (u) => {
          if (u) {
            const userObj = {
              id: u.id,
              name: `${u.first_name || ''} ${u.last_name || ''}`.trim() || u.name || u.email,
              email: u.email,
              role: u.role || 'mentee',
              title: 'Platform Member',
              company: 'ProMentor',
              avatarUrl: '/images/avatars/default.svg',
              goals: [],
              joinedAt: u.created_at ? u.created_at.split('T')[0] : '2026-10-18'
            };
            localStorage.setItem('pm_auth_user', JSON.stringify(userObj));
            this.store.currentUser.set(userObj);
            const target = q['redirect'] || (userObj.role === 'mentor' ? '/mentor/dashboard' : '/member/dashboard');
            this.router.navigateByUrl(target);
          }
        },
        error: () => {
          const target = q['redirect'] || '/member/dashboard';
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

    this.http.get<{ client_id: string; provider: string }>(`${environment.apiUrl}/auth/oauth/google/config`).subscribe({
      next: (cfg) => {
        this.googleLoading.set(false);
        if (!cfg.client_id) {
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
                if (session.user.role === 'mentor') {
                  this.router.navigate(['/mentor/dashboard']);
                } else if (session.user.role === 'admin') {
                  this.router.navigate(['/admin/dashboard']);
                } else {
                  this.router.navigate(['/member/dashboard']);
                }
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
        const returnUrl = this.route.snapshot.queryParams['returnUrl'] || this.route.snapshot.queryParams['redirect'];
        if (returnUrl) {
          this.router.navigateByUrl(returnUrl);
          return;
        }
        const targetRole = session.user.role || this.selectedRole;
        if (targetRole === 'mentor') {
          this.router.navigate(['/mentor/dashboard']);
        } else if (targetRole === 'admin') {
          this.router.navigate(['/admin/dashboard']);
        } else {
          this.router.navigate(['/member/dashboard']);
        }
      },
      error: (err) => {
        this.isLoading.set(false);
        this.errorMessage.set(err.error?.error || 'Invalid email or password. Please try again.');
      }
    });
  }
}


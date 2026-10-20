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
    if (q['oauth_token']) {
      localStorage.setItem('pm_auth_token', q['oauth_token']);
      if (q['refresh_token']) {
        localStorage.setItem('pm_refresh_token', q['refresh_token']);
      }
      this.authRepo.getCurrentUser().subscribe({
        next: (user) => {
          if (user) {
            this.store.currentUser.set(user);
            const target = q['redirect'] || (user.role === 'mentor' ? '/mentor/dashboard' : '/member/dashboard');
            this.router.navigateByUrl(target);
          }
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
        if (this.selectedRole === 'mentor') {
          this.router.navigate(['/mentor/dashboard']);
        } else if (this.selectedRole === 'admin') {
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


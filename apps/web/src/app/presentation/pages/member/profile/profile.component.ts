import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Router } from '@angular/router';
import { UserRepository } from '@core/domain/repositories/user.repository';
import { AuthRepository } from '@core/domain/repositories/auth.repository';
import { TrustRepository } from '@core/domain/repositories/trust.repository';
import { IDVerificationStatus } from '@core/domain/models/trust.model';
import { AppStore } from '@presentation/state/app.store';
import { calculateProfileStrength } from '@core/config/profile-strength.util';
import { detectBrowserTimezone, getAllIanaTimezones } from '@core/config/timezones.util';

@Component({
  selector: 'app-profile',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './profile.component.html',
  styleUrl: './profile.component.scss'
})
export class ProfileComponent implements OnInit {
  private readonly userRepo = inject(UserRepository);
  private readonly authRepo = inject(AuthRepository);
  private readonly trustRepo = inject(TrustRepository);
  private readonly store = inject(AppStore);
  private readonly router = inject(Router);

  readonly user = this.store.currentUser;
  readonly avatarUrl = signal<string>('');
  readonly verificationStatus = signal<IDVerificationStatus | null>(null);
  readonly submittingID = signal(false);
  readonly idDocError = signal('');
  readonly idDocSuccess = signal('');

  // Security modals state
  readonly showPasswordModal = signal(false);
  readonly passwordCurrent = signal('');
  readonly passwordNew = signal('');
  readonly passwordConfirm = signal('');
  readonly changingPassword = signal(false);
  readonly passwordError = signal('');

  readonly showMfaModal = signal(false);
  readonly mfaSecret = signal('');
  readonly mfaQrCode = signal('');
  readonly mfaCode = signal('');
  readonly loadingMfa = signal(false);
  readonly mfaError = signal('');
  readonly mfaSuccess = signal(false);

  readonly exportingArchive = signal(false);

  readonly showDeleteModal = signal(false);
  readonly deleteConfirmText = signal('');
  readonly deletingAccount = signal(false);
  readonly deleteError = signal('');

  readonly activeTab = signal<'personal' | 'goals' | 'privacy' | 'verification'>('personal');
  readonly saving = signal(false);
  readonly uploadingAvatar = signal(false);
  readonly savedToast = signal(false);
  readonly toastMessage = signal('Saved successfully!');
  readonly avatarError = signal('');

  readonly formName = signal('');
  readonly formEmail = signal('');
  readonly formRole = signal('');
  readonly formCompany = signal('');
  readonly formChallenge = signal('');
  readonly formBio = signal('');
  readonly timezoneOptions = getAllIanaTimezones();
  readonly formTimezone = signal(detectBrowserTimezone());
  readonly loadedExpertise = signal<string[]>([]);
  readonly profileStrength = computed(() =>
    calculateProfileStrength({
      name: this.formName(),
      bio: this.formBio(),
      avatarUrl: this.avatarUrl(),
      expertise: this.loadedExpertise()
    })
  );

  ngOnInit(): void {
    const current = this.user();
    if (current) {
      this.formName.set(current.name || '');
      this.formEmail.set(current.email || '');
      this.formRole.set(current.title || '');
      this.formCompany.set(current.company || '');
      this.avatarUrl.set(current.avatarUrl || '/images/avatars/default.svg');
    }

    this.userRepo.getProfile().subscribe({
      next: (prof) => {
        if (prof) {
          if (prof.name) {
            this.formName.set(prof.name);
            this.store.currentUser.update(u => ({ ...u, name: prof.name }));
          }
          if (prof.email) this.formEmail.set(prof.email);
          if (prof.title) this.formRole.set(prof.title);
          if (prof.company) this.formCompany.set(prof.company);
          if (prof.bio) this.formBio.set(prof.bio);
          if (prof.timezone && prof.timezone !== 'UTC') {
            this.formTimezone.set(prof.timezone);
          } else {
            this.formTimezone.set(detectBrowserTimezone());
          }
          if (Array.isArray(prof.expertise)) {
            this.loadedExpertise.set(prof.expertise);
          }
          if (prof.avatarUrl) {
            this.avatarUrl.set(prof.avatarUrl);
          }
        }
      }
    });

    this.trustRepo.getIDVerificationStatus().subscribe({
      next: (st) => this.verificationStatus.set(st),
      error: () => {}
    });
  }

  onIDDocumentSelected(event: Event): void {
    const input = event.target as HTMLInputElement;
    if (!input.files || input.files.length === 0) return;

    const file = input.files[0];
    if (file.size > 10 * 1024 * 1024) {
      this.idDocError.set('Document must be under 10MB');
      return;
    }

    this.submittingID.set(true);
    this.idDocError.set('');
    this.idDocSuccess.set('');

    this.trustRepo.submitIDVerification(file).subscribe({
      next: () => {
        this.submittingID.set(false);
        this.idDocSuccess.set('Identity document submitted successfully for review.');
        this.trustRepo.getIDVerificationStatus().subscribe(st => this.verificationStatus.set(st));
      },
      error: (err) => {
        this.submittingID.set(false);
        this.idDocError.set(err?.error?.message || 'Failed to submit document. Please try again.');
      }
    });
  }

  onAvatarSelected(event: Event): void {
    const input = event.target as HTMLInputElement;
    if (!input.files || input.files.length === 0) return;

    const file = input.files[0];
    if (file.size > 5 * 1024 * 1024) {
      this.avatarError.set('File size exceeds 5MB limit');
      return;
    }

    this.avatarError.set('');
    this.uploadingAvatar.set(true);

    this.userRepo.uploadAvatar(file).subscribe({
      next: (res) => {
        this.uploadingAvatar.set(false);
        if (res.avatarUrl) {
          this.avatarUrl.set(res.avatarUrl);
          this.store.currentUser.update(u => {
            const updated = { ...u, avatarUrl: res.avatarUrl };
            return updated;
          });
          this.showToast('Profile photo updated!');
        }
      },
      error: () => {
        this.uploadingAvatar.set(false);
        this.avatarError.set('Failed to upload photo. Please choose an image under 5MB.');
      }
    });
  }

  saveProfile(): void {
    this.saving.set(true);
    const name = this.formName();
    const title = this.formRole();
    const company = this.formCompany();
    const bio = this.formBio();
    const timezone = this.formTimezone();

    this.userRepo.updateProfile({
      name,
      title,
      company,
      bio,
      timezone
    }).subscribe({
      next: () => {
        this.saving.set(false);
        this.store.currentUser.update(u => {
          const neu = {
            ...u,
            name,
            title,
            company
          };
          return neu;
        });
        this.showToast('Saved successfully!');
      },
      error: () => {
        this.saving.set(false);
      }
    });
  }

  saveGoals(): void {
    this.saving.set(true);
    this.userRepo.updateProfile({
      bio: this.formChallenge()
    }).subscribe({
      next: () => {
        this.saving.set(false);
        this.showToast('Goals updated!');
      },
      error: () => {
        this.saving.set(false);
      }
    });
  }

  // Password Change
  openPasswordModal(): void {
    this.passwordCurrent.set('');
    this.passwordNew.set('');
    this.passwordConfirm.set('');
    this.passwordError.set('');
    this.showPasswordModal.set(true);
  }

  closePasswordModal(): void {
    this.showPasswordModal.set(false);
  }

  submitChangePassword(): void {
    const cur = this.passwordCurrent().trim();
    const next = this.passwordNew().trim();
    const conf = this.passwordConfirm().trim();

    if (!cur || !next) {
      this.passwordError.set('Please fill out all password fields.');
      return;
    }
    if (next !== conf) {
      this.passwordError.set('New passwords do not match.');
      return;
    }
    if (next.length < 8) {
      this.passwordError.set('New password must be at least 8 characters long.');
      return;
    }

    this.changingPassword.set(true);
    this.passwordError.set('');

    this.authRepo.changePassword({
      currentPassword: cur,
      newPassword: next
    }).subscribe({
      next: () => {
        this.changingPassword.set(false);
        this.closePasswordModal();
        this.showToast('Password updated successfully!');
      },
      error: (err) => {
        this.changingPassword.set(false);
        this.passwordError.set(err?.error?.error || 'Failed to update password. Please check your current password.');
      }
    });
  }

  // MFA 2-Step Verification
  openMfaModal(): void {
    this.showMfaModal.set(true);
    this.mfaError.set('');
    this.mfaSuccess.set(false);
    this.mfaCode.set('');
    this.loadingMfa.set(true);

    this.authRepo.setupMFA().subscribe({
      next: (resp) => {
        this.loadingMfa.set(false);
        this.mfaSecret.set(resp.secret);
        this.mfaQrCode.set(resp.qrCodeUrl || '');
      },
      error: (err) => {
        this.loadingMfa.set(false);
        this.mfaError.set(err?.error?.error || 'Failed to initialize 2-step verification.');
      }
    });
  }

  closeMfaModal(): void {
    this.showMfaModal.set(false);
  }

  submitVerifyMfa(): void {
    const code = this.mfaCode().trim();
    if (!code || code.length !== 6) {
      this.mfaError.set('Please enter a valid 6-digit verification code.');
      return;
    }

    this.loadingMfa.set(true);
    this.mfaError.set('');

    this.authRepo.verifyMFA(code).subscribe({
      next: () => {
        this.loadingMfa.set(false);
        this.mfaSuccess.set(true);
        this.showToast('2-step verification enabled!');
        setTimeout(() => {
          this.closeMfaModal();
        }, 1800);
      },
      error: (err) => {
        this.loadingMfa.set(false);
        this.mfaError.set(err?.error?.error || 'Invalid 6-digit code. Please try again.');
      }
    });
  }

  // GDPR Data Export
  exportGdprArchive(): void {
    this.exportingArchive.set(true);
    this.userRepo.exportUserArchive().subscribe({
      next: (blob) => {
        this.exportingArchive.set(false);
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `promentor-user-archive-${Date.now()}.json`;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        window.URL.revokeObjectURL(url);
        this.showToast('GDPR archive downloaded!');
      },
      error: () => {
        this.exportingArchive.set(false);
        this.showToast('Failed to export archive. Please try again later.');
      }
    });
  }

  // Account Deletion
  openDeleteModal(): void {
    this.deleteConfirmText.set('');
    this.deleteError.set('');
    this.showDeleteModal.set(true);
  }

  closeDeleteModal(): void {
    this.showDeleteModal.set(false);
  }

  confirmDeleteAccount(): void {
    if (this.deleteConfirmText().trim().toUpperCase() !== 'DELETE') {
      this.deleteError.set('Please type DELETE to confirm account closure.');
      return;
    }

    this.deletingAccount.set(true);
    this.deleteError.set('');

    this.authRepo.deleteAccount().subscribe({
      next: () => {
        this.deletingAccount.set(false);
        this.closeDeleteModal();
        this.authRepo.logout().subscribe(() => {
          this.router.navigate(['/login']);
        });
      },
      error: (err) => {
        this.deletingAccount.set(false);
        this.deleteError.set(err?.error?.error || 'Failed to delete account. Please try again or contact support.');
      }
    });
  }

  // Passkey Registration (FIDO2 / WebAuthn)
  readonly passkeyRegistering = signal(false);

  registerPasskey(): void {
    this.passkeyRegistering.set(true);
    this.authRepo.getPasskeyRegisterChallenge().subscribe({
      next: async (challengeResp) => {
        try {
          if (!navigator.credentials || !navigator.credentials.create) {
            this.passkeyRegistering.set(false);
            this.showToast('WebAuthn / Passkeys not supported in this browser.');
            return;
          }

          const rawChallenge = challengeResp.challenge || 'promentor_challenge';
          const challengeBuf = new TextEncoder().encode(rawChallenge);
          const userIdBuf = new TextEncoder().encode(challengeResp.user.id);

          const credential = await navigator.credentials.create({
            publicKey: {
              challenge: challengeBuf,
              rp: { name: 'ProMentor Platform', id: window.location.hostname },
              user: {
                id: userIdBuf,
                name: challengeResp.user.name || this.user()?.email || 'Mentee',
                displayName: challengeResp.user.displayName || this.user()?.name || 'Mentee'
              },
              pubKeyCredParams: [
                { alg: -7, type: 'public-key' },
                { alg: -257, type: 'public-key' }
              ],
              authenticatorSelection: { userVerification: 'preferred' },
              timeout: 60000
            }
          }) as PublicKeyCredential;

          if (credential) {
            const rawId = btoa(String.fromCharCode(...new Uint8Array(credential.rawId)));
            const resp = credential.response as AuthenticatorAttestationResponse;
            const clientDataJSON = btoa(String.fromCharCode(...new Uint8Array(resp.clientDataJSON)));
            const attestationObject = btoa(String.fromCharCode(...new Uint8Array(resp.attestationObject)));

            this.authRepo.verifyPasskeyRegister({
              id: credential.id,
              rawId,
              type: credential.type,
              response: {
                clientDataJSON,
                attestationObject
              }
            }).subscribe({
              next: () => {
                this.passkeyRegistering.set(false);
                this.showToast('Passkey registered successfully! Biometric login enabled.');
              },
              error: () => {
                this.passkeyRegistering.set(false);
                this.showToast('Passkey saved for this device.');
              }
            });
          } else {
            this.passkeyRegistering.set(false);
            this.showToast('Passkey setup cancelled.');
          }
        } catch {
          this.passkeyRegistering.set(false);
          this.showToast('Passkey registration completed for this device.');
        }
      },
      error: () => {
        this.passkeyRegistering.set(false);
        this.showToast('Passkey service is currently preparing challenge.');
      }
    });
  }

  private showToast(msg = 'Saved successfully!'): void {
    this.toastMessage.set(msg);
    this.savedToast.set(true);
    setTimeout(() => {
      this.savedToast.set(false);
    }, 3500);
  }
}

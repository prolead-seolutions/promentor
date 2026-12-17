import { Component, computed, inject, OnInit, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { HttpClient } from '@angular/common/http';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { AdminStore } from '../../../../core/state/admin.store';
import { AdminRepository } from '../../../../core/domain/repositories/admin.repository';
import { AdminUserDetail } from '../../../../core/domain/models/user-governance.model';
import { environment } from '@env/environment';

interface KeyValue {
  label: string;
  value: string;
}

@Component({
  selector: 'app-admin-user-detail',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './admin-user-detail.component.html',
  styleUrl: './admin-user-detail.component.scss'
})
export class AdminUserDetailComponent implements OnInit {
  readonly store = inject(AdminStore);
  private readonly repo = inject(AdminRepository);
  private readonly route = inject(ActivatedRoute);
  private readonly http = inject(HttpClient);

  readonly detail = signal<AdminUserDetail | null>(null);
  readonly loading = signal<boolean>(true);
  readonly loadError = signal<string | null>(null);
  readonly toast = signal<{ kind: 'ok' | 'bad'; text: string } | null>(null);
  readonly processing = signal<boolean>(false);
  readonly strikeReason = signal<string>('');
  readonly commissionOverride = signal<number>(15);

  readonly fullName = computed(() => {
    const d = this.detail();
    if (!d) return '';
    const name = `${d.profile['first_name'] || ''} ${d.profile['last_name'] || ''}`.trim();
    return name || d.email;
  });

  readonly accountRows = computed<KeyValue[]>(() => {
    const d = this.detail();
    if (!d) return [];
    return [
      { label: 'User ID', value: d.id },
      { label: 'Email', value: d.email },
      { label: 'Role', value: d.role },
      { label: 'Joined', value: this.fmtDate(d.createdAt) },
      { label: 'Last updated', value: this.fmtDate(d.updatedAt) },
      { label: 'Two-factor auth', value: d.isMfaEnabled ? 'Enabled' : 'Not enabled' },
      { label: 'Sign-in method', value: d.oauthProvider ? d.oauthProvider : 'Email & password' },
      { label: 'Terms accepted', value: d.termsVersion ? `${d.termsVersion} · ${this.fmtDate(d.termsAcceptedAt)}` : 'No record' }
    ];
  });

  readonly profileRows = computed<KeyValue[]>(() => {
    const p = this.detail()?.profile || {};
    const rows: KeyValue[] = [
      { label: 'First name', value: this.str(p['first_name']) },
      { label: 'Last name', value: this.str(p['last_name']) },
      { label: 'Industry', value: this.str(p['industry']) },
      { label: 'Experience level', value: this.str(p['experience_level']) },
      { label: 'Skills', value: this.str(p['skills']) },
      { label: 'Timezone', value: this.str(p['timezone']) },
      { label: 'Languages', value: this.str(p['languages']) },
      { label: 'LinkedIn', value: this.str(p['linkedin_url']) },
      { label: 'GitHub', value: this.str(p['github_url']) },
      { label: 'Profile completeness', value: p['profile_completeness'] != null ? `${p['profile_completeness']}%` : '—' },
      { label: 'Bio', value: this.str(p['bio']) }
    ];
    if (this.detail()?.role === 'mentor' || p['is_mentor_approved']) {
      rows.push(
        { label: 'Hourly rate', value: p['hourly_rate_cents'] ? `$${(p['hourly_rate_cents'] / 100).toFixed(0)}` : '—' },
        { label: 'Rating', value: p['review_count'] ? `${Number(p['average_rating']).toFixed(1)} (${p['review_count']} reviews)` : 'No reviews yet' },
        { label: 'Accepting mentees', value: p['is_accepting_mentees'] ? 'Yes' : 'No' },
        { label: 'Stripe payouts', value: p['payouts_enabled'] ? 'Enabled' : (p['stripe_connect_id'] ? 'Onboarding incomplete' : 'Not connected') }
      );
    }
    return rows;
  });

  readonly applicationRows = computed<KeyValue[]>(() => {
    const a = this.detail()?.application;
    if (!a) return [];
    return [
      { label: 'Submitted', value: this.fmtDate(a['submitted_at']) },
      { label: 'Current role', value: this.str(a['current_role']) },
      { label: 'Company', value: this.str(a['company']) },
      { label: 'LinkedIn', value: this.str(a['linkedin_url']) },
      { label: 'Reference', value: this.str(a['reference_contact']) },
      { label: 'Requested rate', value: a['hourly_rate_cents'] ? `$${(a['hourly_rate_cents'] / 100).toFixed(0)} / session` : '—' },
      { label: 'Minimum notice', value: this.str(a['min_notice']) },
      { label: 'Weekly commitment', value: this.str(a['weekly_commitment']) },
      { label: 'Mentoring areas', value: this.str(a['mentoring_areas']) },
      { label: 'Mentoring style', value: this.str(a['mentoring_style']) },
      { label: 'Experience', value: this.str(a['experience_summary']) },
      { label: 'Motivation', value: this.str(a['motivation']) },
      { label: 'Review note', value: this.str(a['review_note']) }
    ];
  });

  ngOnInit(): void {
    this.route.paramMap.subscribe(params => {
      const id = params.get('id');
      if (id) this.load(id);
    });
  }

  load(id: string): void {
    this.loading.set(true);
    this.loadError.set(null);
    this.store.getUserDetail(id).subscribe({
      next: d => {
        this.detail.set(d);
        const override = d.profile['commission_override'];
        this.commissionOverride.set(typeof override === 'number' ? override : 15);
        this.loading.set(false);
        if (d.role === 'mentor' || d.profile['is_mentor_approved']) {
          this.store.loadMentorQuality(d.id);
        }
      },
      error: err => {
        this.loading.set(false);
        this.loadError.set(err?.status === 404 ? 'This user does not exist.' : 'Could not load this user. Please try again.');
      }
    });
  }

  private patch(partial: Partial<AdminUserDetail>): void {
    this.detail.update(d => (d ? { ...d, ...partial } : d));
  }

  private patchProfile(partial: Record<string, any>): void {
    this.detail.update(d => (d ? { ...d, profile: { ...d.profile, ...partial } } : d));
  }

  private notify(kind: 'ok' | 'bad', text: string): void {
    this.toast.set({ kind, text });
  }

  private run<T>(obs: import('rxjs').Observable<T>, onOk: (res: T) => void, failText: string): void {
    this.processing.set(true);
    obs.subscribe({
      next: res => {
        this.processing.set(false);
        onOk(res);
      },
      error: () => {
        this.processing.set(false);
        this.notify('bad', failText);
      }
    });
  }

  verifyEmail(): void {
    const d = this.detail();
    if (!d || d.emailVerifiedAt) return;
    this.run(this.store.verifyUserEmail(d.id), res => {
      this.patch({ emailVerifiedAt: res.emailVerifiedAt || new Date().toISOString() });
      this.notify('ok', `Email verified for ${d.email}. They can now sign in.`);
    }, 'Could not verify this email address.');
  }

  toggleActive(): void {
    const d = this.detail();
    if (!d) return;
    const next = !d.isActive;
    this.run(this.repo.toggleUserStatus(d.id, next), () => {
      this.patch({ isActive: next });
      this.notify('ok', `Account ${next ? 'reactivated' : 'suspended'}.`);
    }, 'Account status update failed.');
  }

  changeRole(role: string): void {
    const d = this.detail();
    if (!d || d.role === role) return;
    this.run(this.store.assignUserRole(d.id, role), () => {
      this.patch({ role });
      this.notify('ok', `Role changed to ${role.toUpperCase()}.`);
    }, 'Role assignment failed.');
  }

  toggleMentorApproval(): void {
    const d = this.detail();
    if (!d) return;
    const next = !d.profile['is_mentor_approved'];
    this.run(this.repo.verifyMentor(d.id, next), () => {
      this.patchProfile({ is_mentor_approved: next });
      this.notify('ok', next ? 'Mentor approved and verified.' : 'Mentor accreditation revoked.');
    }, 'Mentor accreditation update failed.');
  }

  toggleShadowban(): void {
    const d = this.detail();
    if (!d) return;
    const next = !d.profile['is_shadowbanned'];
    this.run(this.store.shadowbanUser(d.id, next), () => {
      this.patchProfile({ is_shadowbanned: next });
      this.notify('ok', `Shadowban ${next ? 'enabled' : 'disabled'}.`);
    }, 'Shadowban update failed.');
  }

  revokeSessions(): void {
    const d = this.detail();
    if (!d) return;
    this.run(this.store.revokeSessions(d.id), () => {
      this.detail.update(x => (x ? { ...x, stats: { ...x.stats, activeLoginSessions: 0 } } : x));
      this.notify('ok', 'All active sign-ins were revoked.');
    }, 'Failed to revoke sessions.');
  }

  forcePasswordReset(): void {
    const d = this.detail();
    if (!d) return;
    this.run(this.store.forcePasswordReset(d.id), () => {
      this.notify('ok', `Password reset instructions sent to ${d.email}.`);
    }, 'Password reset failed.');
  }

  issueStrike(): void {
    const d = this.detail();
    if (!d) return;
    const reason = this.strikeReason().trim() || 'Code of conduct violation';
    this.run(this.store.issueUserStrike(d.id, reason, 'warning'), () => {
      this.strikeReason.set('');
      this.notify('ok', `Strike recorded: "${reason}"`);
    }, 'Strike logging failed.');
  }

  saveCommission(): void {
    const d = this.detail();
    if (!d) return;
    this.run(this.store.updateMentorCommission(d.id, this.commissionOverride()), () => {
      this.patchProfile({ commission_override: this.commissionOverride() });
      this.notify('ok', `Platform commission set to ${this.commissionOverride()}%.`);
    }, 'Commission update failed.');
  }

  impersonate(): void {
    const d = this.detail();
    if (!d) return;
    this.run(this.store.impersonateUser(d.id), res => {
      this.notify('ok', `Impersonation token created for ${d.email}: ${res.token.slice(0, 12)}…`);
    }, 'Impersonation failed.');
  }

  /** Opens the applicant's identity document through a short-lived signed URL (audited server-side). */
  openIdentityDocument(): void {
    const d = this.detail();
    const docId = d?.application?.['kyc_document_id'];
    if (!d || !docId) return;
    const origin = environment.apiUrl.replace(/\/api\/v1\/?$/, '');
    this.processing.set(true);
    this.http
      .get<any>(`${environment.apiUrl}/users/kyc-document/${encodeURIComponent(docId)}/signed-url`, { params: { owner_id: d.id } })
      .subscribe({
        next: res => {
          const signed = (res?.data ?? res)?.signed_url as string | undefined;
          if (!signed) {
            this.processing.set(false);
            this.notify('bad', 'Could not issue a signed link for this document.');
            return;
          }
          this.http.get(`${origin}${signed}`, { responseType: 'blob' }).subscribe({
            next: blob => {
              this.processing.set(false);
              window.open(URL.createObjectURL(blob), '_blank', 'noopener');
            },
            error: () => {
              this.processing.set(false);
              this.notify('bad', 'The document could not be opened (link expired or file missing).');
            }
          });
        },
        error: () => {
          this.processing.set(false);
          this.notify('bad', 'You are not authorised to view this document.');
        }
      });
  }

  private str(v: unknown): string {
    if (v === null || v === undefined || v === '') return '—';
    return String(v);
  }

  private fmtDate(v?: string | null): string {
    if (!v) return '—';
    const d = new Date(v);
    return isNaN(d.getTime()) ? '—' : d.toLocaleString('en-GB', { dateStyle: 'medium', timeStyle: 'short' });
  }
}

import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink, ActivatedRoute } from '@angular/router';
import { UserRepository } from '@core/domain/repositories/user.repository';
import { ApiClient } from '@core/infrastructure/api/api-client.service';
import { PurpleVerifiedTickComponent } from '@presentation/components/purple-verified-tick.component';
import { AppStore } from '@presentation/state/app.store';
import { UserProfile } from '@core/domain/models/user.model';

@Component({
  selector: 'app-mentor-profile-setup',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink, PurpleVerifiedTickComponent],
  templateUrl: './mentor-profile-setup.component.html',
  styleUrl: './mentor-profile-setup.component.scss'
})
export class MentorProfileSetupComponent implements OnInit {
  private readonly userRepo = inject(UserRepository);
  private readonly api = inject(ApiClient);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);
  readonly store = inject(AppStore);

  readonly purpleBadge = signal<{ status: string; active: boolean; cert_url?: string; notes?: string; fee_cents: number; paid_at?: string; expires_at?: string } | null>(null);
  readonly purpleCertUrl = signal<string>('');
  readonly purpleNotes = signal<string>('');
  readonly submittingPurpleBadge = signal<boolean>(false);
  readonly payingPurpleBadge = signal<boolean>(false);
  readonly purpleBadgeMsg = signal<string>('');
  readonly purpleBadgeErr = signal<string>('');

  readonly isApproved = computed(() => !!this.store.currentUser().isMentorApproved);
  readonly notice = signal<string | null>(null);

  readonly loading = signal<boolean>(true);
  readonly saving = signal<boolean>(false);
  readonly saveSuccess = signal<boolean>(false);
  readonly errorMessage = signal<string>('');

  // Profile data signals
  readonly mentorId = signal<string>('');
  readonly firstName = signal<string>('');
  readonly lastName = signal<string>('');
  readonly email = signal<string>('');
  readonly title = signal<string>('');
  readonly company = signal<string>('');
  readonly bio = signal<string>('');
  readonly timezone = signal<string>('UTC');
  readonly hourlyRate = signal<number>(180);
  readonly isAcceptingMentees = signal<boolean>(true);
  readonly linkedinUrl = signal<string>('');
  readonly githubUrl = signal<string>('');
  readonly website = signal<string>('');
  readonly avatarUrl = signal<string>('/images/avatars/default.svg');
  readonly expertise = signal<string[]>([]);
  readonly newSkill = signal<string>('');
  readonly languages = signal<string[]>(['English']);
  readonly newLanguage = signal<string>('');

  // Avatar upload
  readonly uploadingAvatar = signal<boolean>(false);
  readonly avatarError = signal<string>('');

  readonly profileCompleteness = computed(() => {
    let score = 20;
    if (this.firstName().trim()) score += 15;
    if (this.title().trim()) score += 15;
    if (this.company().trim()) score += 10;
    if (this.bio().trim().length >= 20) score += 20;
    if (this.expertise().length > 0) score += 10;
    if (this.linkedinUrl().trim() || this.githubUrl().trim()) score += 10;
    return Math.min(100, score);
  });

  readonly timezones = [
    { value: 'UTC', label: 'UTC (Coordinated Universal Time)' },
    { value: 'America/New_York', label: 'EST / EDT (New York, Toronto)' },
    { value: 'America/Chicago', label: 'CST / CDT (Chicago, Dallas)' },
    { value: 'America/Denver', label: 'MST / MDT (Denver, Phoenix)' },
    { value: 'America/Los_Angeles', label: 'PST / PDT (San Francisco, Seattle)' },
    { value: 'Europe/London', label: 'GMT / BST (London, Dublin)' },
    { value: 'Europe/Berlin', label: 'CET / CEST (Berlin, Paris, Amsterdam)' },
    { value: 'Africa/Accra', label: 'GMT (Accra, Lagos)' },
    { value: 'Asia/Dubai', label: 'GST (Dubai, Abu Dhabi)' },
    { value: 'Asia/Kolkata', label: 'IST (Mumbai, New Delhi)' },
    { value: 'Asia/Singapore', label: 'SGT (Singapore, Hong Kong)' },
    { value: 'Asia/Tokyo', label: 'JST (Tokyo, Seoul)' },
    { value: 'Australia/Sydney', label: 'AEST / AEDT (Sydney, Melbourne)' }
  ];

  readonly recommendedTopics = [
    'System Design',
    'Architecture',
    'Distributed Systems',
    'Engineering Leadership',
    'Career Growth',
    'Go / Golang',
    'Cloud Infrastructure',
    'Technical Strategy',
    'Microservices',
    'Kubernetes'
  ];

  ngOnInit(): void {
    const q = this.route.snapshot.queryParams;
    if (q['setup'] === 'required' || q['onboarding']) {
      this.notice.set('setup_required');
    }

    const user = this.store.currentUser();
    if (user) {
      this.mentorId.set(user.id);
      this.avatarUrl.set(user.avatarUrl || '/images/avatars/default.svg');
      this.email.set(user.email || '');
      this.title.set(user.title || '');
      this.company.set(user.company || '');
      if (user.name) {
        const parts = user.name.split(' ');
        this.firstName.set(parts[0] || '');
        this.lastName.set(parts.slice(1).join(' ') || '');
      }
    }

    this.loadPurpleBadge();

    this.userRepo.getProfile().subscribe({
      next: (prof: UserProfile) => {
        if (prof) {
          if (prof.id) this.mentorId.set(prof.id);
          if (prof.firstName) this.firstName.set(prof.firstName);
          if (prof.lastName) this.lastName.set(prof.lastName);
          if (!prof.firstName && prof.name) {
            const parts = prof.name.split(' ');
            this.firstName.set(parts[0] || '');
            this.lastName.set(parts.slice(1).join(' ') || '');
          }
          if (prof.email) this.email.set(prof.email);
          if (prof.title) this.title.set(prof.title);
          if (prof.company) this.company.set(prof.company);
          if (prof.bio) this.bio.set(prof.bio);
          if (prof.avatarUrl) this.avatarUrl.set(prof.avatarUrl);
          if (prof.timezone) this.timezone.set(prof.timezone);
          if (prof.hourlyRate !== undefined && prof.hourlyRate > 0) {
            this.hourlyRate.set(prof.hourlyRate);
          }
          if (prof.isAcceptingMentees !== undefined) {
            this.isAcceptingMentees.set(prof.isAcceptingMentees);
          }
          if (prof.linkedinUrl) this.linkedinUrl.set(prof.linkedinUrl);
          if (prof.githubUrl) this.githubUrl.set(prof.githubUrl);
          if (prof.website) this.website.set(prof.website);
          if (prof.expertise && prof.expertise.length > 0) {
            this.expertise.set([...prof.expertise]);
          } else {
            this.expertise.set(['Engineering', 'Architecture', 'Leadership']);
          }
          if (prof.languages && prof.languages.length > 0) {
            this.languages.set([...prof.languages]);
          }
        }
        this.loading.set(false);
      },
      error: () => {
        this.loading.set(false);
      }
    });
  }

  saveProfile(onSuccess?: () => void): void {
    this.saving.set(true);
    this.errorMessage.set('');
    this.saveSuccess.set(false);

    const fName = this.firstName().trim();
    const lName = this.lastName().trim();
    const fullName = `${fName} ${lName}`.trim();

    const profileData: Partial<UserProfile> = {
      id: this.mentorId(),
      name: fullName,
      firstName: fName,
      lastName: lName,
      title: this.title().trim(),
      company: this.company().trim(),
      bio: this.bio().trim(),
      timezone: this.timezone(),
      hourlyRate: Number(this.hourlyRate()) || 180,
      isAcceptingMentees: this.isAcceptingMentees(),
      expertise: this.expertise(),
      languages: this.languages(),
      linkedinUrl: this.linkedinUrl().trim(),
      githubUrl: this.githubUrl().trim(),
      website: this.website().trim(),
      avatarUrl: this.avatarUrl()
    };

    this.userRepo.updateProfile(profileData).subscribe({
      next: (updated) => {
        this.saving.set(false);
        this.saveSuccess.set(true);

        // Synchronize AppStore currentUser
        this.store.currentUser.update(u => {
          const next = {
            ...u,
            name: fullName || u.name,
            title: this.title() || u.title,
            company: this.company() || u.company,
            avatarUrl: this.avatarUrl() || u.avatarUrl,
            profileComplete: true
          };
          return next;
        });

        if (onSuccess) {
          onSuccess();
          return;
        }

        setTimeout(() => {
          this.saveSuccess.set(false);
        }, 3500);
      },
      error: (err) => {
        this.saving.set(false);
        this.errorMessage.set(err?.error?.message || err?.message || 'Failed to update profile. Please try again.');
      }
    });
  }

  saveAndContinueToApply(): void {
    this.saveProfile(() => {
      this.router.navigate(['/mentor/apply']);
    });
  }

  onAvatarFileSelected(event: Event): void {
    const input = event.target as HTMLInputElement;
    if (!input.files || input.files.length === 0) return;

    const file = input.files[0];
    if (file.size > 5 * 1024 * 1024) {
      this.avatarError.set('Avatar image size must be under 5MB.');
      return;
    }

    this.uploadingAvatar.set(true);
    this.avatarError.set('');

    this.userRepo.uploadAvatar(file).subscribe({
      next: (res) => {
        this.uploadingAvatar.set(false);
        if (res?.avatarUrl) {
          this.avatarUrl.set(res.avatarUrl);
          this.store.currentUser.update(u => {
            const next = { ...u, avatarUrl: res.avatarUrl };
            return next;
          });
        }
      },
      error: (err) => {
        this.uploadingAvatar.set(false);
        this.avatarError.set(err?.error?.message || 'Avatar upload failed.');
      }
    });
  }

  toggleAcceptingMentees(): void {
    this.isAcceptingMentees.update(v => !v);
  }

  addSkill(topic?: string): void {
    const skillToAdd = (topic || this.newSkill()).trim();
    if (!skillToAdd) return;
    const current = this.expertise();
    if (!current.some(s => s.toLowerCase() === skillToAdd.toLowerCase())) {
      this.expertise.set([...current, skillToAdd]);
    }
    if (!topic) {
      this.newSkill.set('');
    }
  }

  removeSkill(index: number): void {
    const current = [...this.expertise()];
    current.splice(index, 1);
    this.expertise.set(current);
  }

  addLanguage(): void {
    const lang = this.newLanguage().trim();
    if (!lang) return;
    const current = this.languages();
    if (!current.some(l => l.toLowerCase() === lang.toLowerCase())) {
      this.languages.set([...current, lang]);
    }
    this.newLanguage.set('');
  }

  removeLanguage(index: number): void {
    const current = [...this.languages()];
    current.splice(index, 1);
    this.languages.set(current);
  }

  previewPublicProfile(): void {
    const id = this.mentorId() || this.store.currentUser().id;
    if (!id) {
      this.errorMessage.set('Save your profile first before previewing your public page.');
      return;
    }
    const path = this.router.serializeUrl(this.router.createUrlTree(['/mentors', id]));
    const fullUrl = new URL(path, window.location.origin).href;
    const link = document.createElement('a');
    link.href = fullUrl;
    link.target = '_blank';
    link.rel = 'noopener noreferrer';
    link.click();
  }

  loadPurpleBadge(): void {
    this.api.get<any>('/users/me/purple-badge').subscribe({
      next: (res) => {
        this.purpleBadge.set(res);
        if (res?.cert_url) this.purpleCertUrl.set(res.cert_url);
        if (res?.notes) this.purpleNotes.set(res.notes);
      },
      error: () => {}
    });
  }

  submitPurpleBadge(): void {
    if (!this.purpleCertUrl().trim()) {
      this.purpleBadgeErr.set('Please provide a link to your certification or credential.');
      return;
    }
    this.submittingPurpleBadge.set(true);
    this.purpleBadgeErr.set('');
    this.purpleBadgeMsg.set('');
    this.api.post<any>('/users/me/purple-badge/submit', {
      cert_url: this.purpleCertUrl().trim(),
      notes: this.purpleNotes().trim()
    }).subscribe({
      next: (res) => {
        this.submittingPurpleBadge.set(false);
        this.purpleBadge.set(res);
        this.purpleBadgeMsg.set('Certification submitted for admin approval.');
      },
      error: (err) => {
        this.submittingPurpleBadge.set(false);
        this.purpleBadgeErr.set(err?.error?.error || 'Unable to submit certification.');
      }
    });
  }

  withdrawPurpleBadge(): void {
    this.submittingPurpleBadge.set(true);
    this.purpleBadgeErr.set('');
    this.purpleBadgeMsg.set('');
    this.api.delete<any>('/users/me/purple-badge').subscribe({
      next: (res) => {
        this.submittingPurpleBadge.set(false);
        this.purpleBadge.set(res);
        this.purpleCertUrl.set('');
        this.purpleNotes.set('');
        this.purpleBadgeMsg.set('Pending certification request withdrawn.');
      },
      error: (err) => {
        this.submittingPurpleBadge.set(false);
        this.purpleBadgeErr.set(err?.error?.error || 'Unable to withdraw request.');
      }
    });
  }

  payPurpleBadge(): void {
    this.payingPurpleBadge.set(true);
    this.purpleBadgeErr.set('');
    this.purpleBadgeMsg.set('');
    this.api.post<any>('/users/me/purple-badge/pay', {}).subscribe({
      next: (res) => {
        this.payingPurpleBadge.set(false);
        this.purpleBadge.set(res);
        this.purpleBadgeMsg.set('Payment confirmed! Your purple verification badge is now active.');
      },
      error: (err) => {
        this.payingPurpleBadge.set(false);
        this.purpleBadgeErr.set(err?.error?.error || 'Payment failed. Please try again.');
      }
    });
  }
}

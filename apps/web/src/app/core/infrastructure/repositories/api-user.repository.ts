import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';
import { UserRepository } from '../../domain/repositories/user.repository';
import {
  User,
  UserProfile,
  UserPreferences,
  AccountSettings,
  LearningStreak,
  Achievement,
  OnboardingChecklist,
  MentorApplication,
  UserActivity
} from '../../domain/models/user.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiUserRepository extends UserRepository {
  private readonly api = inject(ApiClient);

  getMe(): Observable<User> {
    return this.api.get<any>('/users/me').pipe(
      map(u => ({
        id: u?.id || '',
        name: u?.first_name ? `${u.first_name} ${u.last_name || ''}`.trim() : (u?.name || u?.email?.split('@')[0] || 'Mentee'),
        email: u?.email || '',
        role: u?.role || 'mentee',
        title: u?.experience_level || 'Mentee',
        company: u?.industry || '',
        avatarUrl: u?.avatar_url || '',
        goals: [],
        joinedAt: u?.created_at ? u.created_at.split('T')[0] : '',
        isMentorApproved: u?.is_mentor_approved ?? false,
        profileComplete: u?.profile_complete ?? false,
        hasMentorApplication: u?.has_mentor_application ?? false,
        applicationStatus: u?.application_status || (u?.is_mentor_approved ? 'approved' : 'none')
      }))
    );
  }

  getMyPermissions(): Observable<string[]> {
    return this.api.get<string[]>('/users/me/permissions');
  }

  getProfile(): Observable<UserProfile> {
    return this.api.get<any>('/users/me/profile').pipe(
      map(p => {
        const firstName = p?.first_name || '';
        const lastName = p?.last_name || '';
        const fullName = firstName ? `${firstName} ${lastName}`.trim() : (p?.name || '');
        return {
          id: p?.user_id || p?.id || '',
          name: fullName,
          firstName: firstName,
          lastName: lastName,
          email: p?.email || '',
          role: p?.is_mentor_approved ? 'mentor' : 'mentee',
          title: p?.experience_level || '',
          company: p?.industry || '',
          avatarUrl: p?.avatar_url || '',
          bio: p?.bio || '',
          phone: p?.phone || '',
          linkedinUrl: p?.linkedin_url || p?.linked_in_url || '',
          githubUrl: p?.github_url || '',
          timezone: p?.timezone || 'UTC',
          hourlyRate: p?.hourly_rate_cents ? Math.round(p.hourly_rate_cents / 100) : 0,
          yearsOfExperience: p?.years_of_experience || 0,
          isAcceptingMentees: p?.is_accepting_mentees ?? true,
          languages: typeof p?.languages === 'string' && p.languages.trim().length > 0
            ? p.languages.split(',').map((s: string) => s.trim()).filter((s: string) => s.length > 0)
            : ['English'],
          expertise: typeof p?.skills === 'string' && p.skills.trim().length > 0
            ? p.skills.split(',').map((s: string) => s.trim()).filter((s: string) => s.length > 0)
            : [],
          goals: [],
          joinedAt: p?.created_at ? p.created_at.split('T')[0] : ''
        };
      })
    );
  }

  updateProfile(profile: Partial<UserProfile>): Observable<UserProfile> {
    const firstName = profile.firstName !== undefined ? profile.firstName : (profile.name?.split(' ')[0] || '');
    const lastName = profile.lastName !== undefined ? profile.lastName : (profile.name?.split(' ').slice(1).join(' ') || '');
    const fullName = `${firstName} ${lastName}`.trim();

    const payload: any = {
      first_name: firstName,
      last_name: lastName,
      bio: profile.bio || '',
      industry: profile.company || '',
      experience_level: profile.title || '',
      skills: (profile.expertise || []).join(', '),
      timezone: profile.timezone || 'UTC',
      languages: (profile.languages || ['English']).join(', '),
      linkedin_url: profile.linkedinUrl || '',
      github_url: profile.githubUrl || '',
      hourly_rate_cents: profile.hourlyRate !== undefined ? Math.round(profile.hourlyRate * 100) : undefined,
      is_accepting_mentees: profile.isAcceptingMentees
    };
    return this.api.put<any>('/users/me/profile', payload).pipe(
      map(() => ({
        id: profile.id || '',
        name: fullName || profile.name || '',
        firstName: firstName,
        lastName: lastName,
        email: profile.email || '',
        role: profile.role || 'mentor',
        title: profile.title || '',
        company: profile.company || '',
        avatarUrl: profile.avatarUrl || '',
        bio: profile.bio || '',
        phone: profile.phone || '',
        linkedinUrl: profile.linkedinUrl || '',
        githubUrl: profile.githubUrl || '',
        timezone: profile.timezone || 'UTC',
        hourlyRate: profile.hourlyRate || 0,
        yearsOfExperience: profile.yearsOfExperience || 0,
        isAcceptingMentees: profile.isAcceptingMentees ?? true,
        languages: profile.languages || ['English'],
        expertise: profile.expertise || [],
        goals: profile.goals || [],
        joinedAt: profile.joinedAt || ''
      }))
    );
  }

  uploadAvatar(file: File): Observable<{ avatarUrl: string }> {
    const formData = new FormData();
    formData.append('avatar', file);
    return this.api.patch<any>('/users/me/avatar', formData).pipe(
      map(res => ({ avatarUrl: res?.avatarUrl || res?.avatar_url || '' }))
    );
  }

  updateSettings(settings: Partial<AccountSettings>): Observable<AccountSettings> {
    return this.api.patch<AccountSettings>('/users/me/settings', settings);
  }

  updatePreferences(preferences: Partial<UserPreferences>): Observable<UserPreferences> {
    return this.api.patch<UserPreferences>('/users/me/preferences', preferences);
  }

  getStreak(): Observable<LearningStreak> {
    return this.api.get<any>('/users/me/streak').pipe(
      map(s => ({
        currentStreakDays: s?.current_streak || 0,
        longestStreakDays: s?.longest_streak || 0,
        lastCheckInDate: s?.last_check_in || '',
        checkedInToday: s?.checked_in_today || false,
        totalCheckIns: s?.total_check_ins || 0
      }))
    );
  }

  checkInStreak(): Observable<LearningStreak> {
    return this.api.post<any>('/users/me/streak/check-in', {}).pipe(
      map(s => ({
        currentStreakDays: s?.current_streak || 0,
        longestStreakDays: s?.longest_streak || 0,
        lastCheckInDate: s?.last_check_in || new Date().toISOString(),
        checkedInToday: s?.checked_in_today ?? true,
        totalCheckIns: s?.total_check_ins || 0
      }))
    );
  }

  getAchievements(): Observable<Achievement[]> {
    return this.api.get<Achievement[]>('/users/me/achievements');
  }

  getOnboardingChecklist(): Observable<OnboardingChecklist> {
    return this.api.get<OnboardingChecklist>('/users/me/onboarding');
  }

  completeOnboardingStep(stepId: string): Observable<OnboardingChecklist> {
    return this.api.patch<OnboardingChecklist>(`/users/me/onboarding/${stepId}`, {});
  }

  applyMentor(application: Partial<MentorApplication>): Observable<MentorApplication> {
    return this.api.post<MentorApplication>('/users/me/apply-mentor', application);
  }

  getMyApplication(): Observable<MentorApplication | null> {
    return this.api.get<MentorApplication | null>('/users/me/application');
  }

  getUserActivity(): Observable<UserActivity[]> {
    return this.api.get<UserActivity[]>('/users/me/activity');
  }

  endorseSkill(mentorId: string, skill: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/users/mentors/${mentorId}/endorse`, { skill });
  }

  exportUserArchive(): Observable<Blob> {
    return this.api.get<Blob>('/users/me/export-archive');
  }
}

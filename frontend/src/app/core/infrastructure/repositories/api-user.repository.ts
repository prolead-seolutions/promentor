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
        name: u?.first_name ? `${u.first_name} ${u.last_name || ''}`.trim() : (u?.name || u?.email?.split('@')[0] || 'Member'),
        email: u?.email || '',
        role: u?.role || 'mentee',
        title: u?.experience_level || 'Member',
        company: u?.industry || '',
        avatarUrl: u?.avatar_url || '',
        goals: [],
        joinedAt: u?.created_at ? u.created_at.split('T')[0] : ''
      }))
    );
  }

  getMyPermissions(): Observable<string[]> {
    return this.api.get<string[]>('/users/me/permissions');
  }

  getProfile(): Observable<UserProfile> {
    return this.api.get<any>('/users/me/profile').pipe(
      map(p => {
        const fullName = p?.first_name ? `${p.first_name} ${p.last_name || ''}`.trim() : '';
        return {
          id: p?.user_id || p?.id || '',
          name: fullName,
          email: p?.email || '',
          role: p?.is_mentor_approved ? 'mentor' : 'mentee',
          title: p?.experience_level || '',
          company: p?.industry || '',
          avatarUrl: p?.avatar_url || '',
          bio: p?.bio || '',
          phone: p?.phone || '',
          linkedinUrl: p?.linked_in_url || '',
          timezone: p?.timezone || 'UTC',
          hourlyRate: p?.hourly_rate_cents ? Math.round(p.hourly_rate_cents / 100) : 0,
          yearsOfExperience: p?.years_of_experience || 0,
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
    const payload = {
      first_name: profile.name?.split(' ')[0],
      last_name: profile.name?.split(' ').slice(1).join(' '),
      bio: profile.bio,
      industry: profile.company,
      experience_level: profile.title,
      skills: (profile.expertise || []).join(', '),
      timezone: profile.timezone
    };
    return this.api.put<any>('/users/me/profile', payload).pipe(
      map(() => ({
        id: profile.id || '',
        name: profile.name || '',
        email: profile.email || '',
        role: profile.role || 'mentee',
        title: profile.title || '',
        company: profile.company || '',
        avatarUrl: profile.avatarUrl || '',
        bio: profile.bio || '',
        phone: profile.phone || '',
        timezone: profile.timezone || 'UTC',
        hourlyRate: profile.hourlyRate || 0,
        yearsOfExperience: profile.yearsOfExperience || 0,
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

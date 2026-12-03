import { Observable } from 'rxjs';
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
} from '../models/user.model';

export abstract class UserRepository {
  abstract getMe(): Observable<User>;
  abstract getMyPermissions(): Observable<string[]>;
  abstract getProfile(): Observable<UserProfile>;
  abstract updateProfile(profile: Partial<UserProfile>): Observable<UserProfile>;
  abstract uploadAvatar(file: File): Observable<{ avatarUrl: string }>;
  abstract updateSettings(settings: Partial<AccountSettings>): Observable<AccountSettings>;
  abstract updatePreferences(preferences: Partial<UserPreferences>): Observable<UserPreferences>;
  abstract getOnboardingChecklist(): Observable<OnboardingChecklist>;
  abstract completeOnboardingStep(stepId: string): Observable<OnboardingChecklist>;
  abstract getUserActivity(): Observable<UserActivity[]>;
  abstract applyMentor(application: Partial<MentorApplication>): Observable<MentorApplication>;
  abstract getMyApplication(): Observable<MentorApplication | null>;
  abstract getStreak(): Observable<LearningStreak>;
  abstract checkInStreak(): Observable<LearningStreak>;
  abstract getAchievements(): Observable<Achievement[]>;
  abstract exportUserArchive(): Observable<Blob>;
  abstract endorseSkill(mentorId: string, skill: string): Observable<{ success: boolean }>;
}

import { UserProfile } from '../domain/models/user.model';

/**
 * Single shared profile-strength calculation used across both
 * /mentee/dashboard and /mentee/profile so the percentage never diverges.
 */
export function calculateProfileStrength(prof: Partial<UserProfile> | null | undefined): number {
  if (!prof) return 25;
  let score = 25;
  if (prof.name && prof.name.trim().length > 0) score += 25;
  if (prof.bio && prof.bio.trim().length > 0) score += 20;
  if (prof.avatarUrl && !prof.avatarUrl.endsWith('/default.svg')) score += 15;
  if (prof.expertise && prof.expertise.length > 0) score += 15;
  return Math.min(score, 100);
}

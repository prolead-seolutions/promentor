import { Observable } from 'rxjs';
import { AdminStats, AdminUserSummary } from '../models';

export abstract class UsersRepository {
  abstract getStats(): Observable<AdminStats>;
  abstract listUsers(role?: string, page?: number): Observable<{ users: AdminUserSummary[]; total: number }>;
  abstract toggleUserStatus(userId: string, isActive: boolean): Observable<{ success: boolean }>;
  abstract verifyMentor(mentorId: string, isApproved: boolean): Observable<{ success: boolean }>;
  abstract shadowbanUser(userId: string, isShadowbanned: boolean): Observable<{ success: boolean }>;
}

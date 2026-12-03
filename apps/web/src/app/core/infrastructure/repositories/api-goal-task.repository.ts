import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';
import { GoalTaskRepository } from '../../domain/repositories/goal-task.repository';
import { GoalTask, CreateGoalTaskRequest, GoalTaskStatus } from '../../domain/models/goal-task.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiGoalTaskRepository extends GoalTaskRepository {
  private readonly api = inject(ApiClient);

  private mapFromDbStatus(s?: string): GoalTaskStatus {
    if (s === 'completed' || s === 'done') return 'done';
    if (s === 'in_review' || s === 'review') return 'review';
    if (s === 'in_progress') return 'in_progress';
    return 'todo';
  }

  private mapToDbStatus(s: GoalTaskStatus): string {
    if (s === 'done') return 'completed';
    if (s === 'review') return 'in_review';
    return s;
  }

  listTasks(goalId?: string): Observable<GoalTask[]> {
    return this.api.get<any>('/goals/tasks', { params: { goalId: goalId || '' } }).pipe(
      map(res => {
        const data = res?.data ?? res;
        const list = Array.isArray(data) ? data : (data?.tasks || []);
        return list.map((t: any) => ({
          id: t.id,
          goalId: t.goal_id || t.goalId,
          userId: t.mentee_id || t.userId,
          mentorId: t.mentor_id || t.mentorId,
          title: t.title,
          description: t.description,
          status: this.mapFromDbStatus(t.status),
          priority: t.priority || 'high',
          dueDate: t.due_date ? t.due_date.split('T')[0] : t.dueDate,
          reviewNotes: t.mentor_feedback || t.reviewNotes,
          createdAt: t.created_at || t.createdAt
        }));
      })
    );
  }

  createTask(task: CreateGoalTaskRequest): Observable<GoalTask> {
    const payload: any = {
      title: task.title,
      description: task.description || '',
      priority: task.priority || 'high',
      due_date: task.dueDate ? new Date(task.dueDate).toISOString() : null
    };
    if (task.mentorId) payload.mentor_id = task.mentorId;
    if (task.menteeId) payload.mentee_id = task.menteeId;
    return this.api.post<any>('/goals/tasks', payload).pipe(
      map(res => {
        const t = res?.data ?? res;
        return {
          id: t.id,
          goalId: t.goal_id || t.goalId,
          userId: t.mentee_id || t.userId,
          mentorId: t.mentor_id || t.mentorId,
          title: t.title,
          description: t.description,
          status: this.mapFromDbStatus(t.status),
          priority: task.priority || 'high',
          dueDate: t.due_date ? t.due_date.split('T')[0] : t.dueDate,
          reviewNotes: t.mentor_feedback || t.reviewNotes,
          createdAt: t.created_at || t.createdAt
        };
      })
    );
  }

  updateTaskStatus(taskId: string, status: GoalTaskStatus): Observable<GoalTask> {
    const apiStatus = this.mapToDbStatus(status);
    return this.api.patch<any>(`/goals/tasks/${taskId}/status`, { status: apiStatus }).pipe(
      map(res => res?.data ?? res)
    );
  }

  reviewTask(taskId: string, notes: string): Observable<GoalTask> {
    return this.api.post<any>(`/goals/tasks/${taskId}/review`, { mentor_feedback: notes, status: 'completed' }).pipe(
      map(res => res?.data ?? res)
    );
  }

  deleteTask(taskId: string): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>(`/goals/tasks/${taskId}`);
  }
}

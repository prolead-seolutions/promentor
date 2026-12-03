import { Observable } from 'rxjs';
import { GoalTask, CreateGoalTaskRequest, GoalTaskStatus } from '../models/goal-task.model';

export abstract class GoalTaskRepository {
  abstract listTasks(goalId?: string): Observable<GoalTask[]>;
  abstract createTask(task: CreateGoalTaskRequest): Observable<GoalTask>;
  abstract updateTaskStatus(taskId: string, status: GoalTaskStatus): Observable<GoalTask>;
  abstract reviewTask(taskId: string, notes: string): Observable<GoalTask>;
  abstract deleteTask(taskId: string): Observable<{ success: boolean }>;
}

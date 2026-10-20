export type GoalTaskStatus = 'todo' | 'in_progress' | 'review' | 'done';

export interface GoalTask {
  id: string;
  goalId?: string;
  userId: string;
  mentorId?: string;
  title: string;
  description?: string;
  status: GoalTaskStatus;
  priority: 'low' | 'medium' | 'high';
  dueDate?: string;
  reviewNotes?: string;
  createdAt: string;
}

export interface CreateGoalTaskRequest {
  title: string;
  description?: string;
  priority?: 'low' | 'medium' | 'high';
  dueDate?: string;
  goalId?: string;
  mentorId?: string;
  menteeId?: string;
}

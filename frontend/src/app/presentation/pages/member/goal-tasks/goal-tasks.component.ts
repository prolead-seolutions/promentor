import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { GoalTaskRepository } from '@core/domain/repositories/goal-task.repository';
import { GoalTask, GoalTaskStatus } from '@core/domain/models/goal-task.model';
import { AppStore } from '@presentation/state/app.store';

@Component({
  selector: 'app-goal-tasks',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './goal-tasks.component.html',
  styleUrl: './goal-tasks.component.scss'
})
export class GoalTasksComponent implements OnInit {
  private readonly taskRepo = inject(GoalTaskRepository);
  readonly store = inject(AppStore);

  tasks = signal<GoalTask[]>([]);
  loading = signal<boolean>(true);
  creating = signal<boolean>(false);
  activeModal = signal<boolean>(false);
  reviewModal = signal<GoalTask | null>(null);
  reviewFeedback = signal<string>('');

  newTaskTitle = signal<string>('');
  newTaskDescription = signal<string>('');
  newTaskPriority = signal<'low' | 'medium' | 'high'>('high');
  newTaskDueDate = signal<string>('');

  readonly todoTasks = computed(() => this.tasks().filter(t => t.status === 'todo'));
  readonly inProgressTasks = computed(() => this.tasks().filter(t => t.status === 'in_progress'));
  readonly reviewTasks = computed(() => this.tasks().filter(t => t.status === 'review'));
  readonly doneTasks = computed(() => this.tasks().filter(t => t.status === 'done'));

  ngOnInit(): void {
    this.loadTasks();
  }

  loadTasks(): void {
    this.loading.set(true);
    this.taskRepo.listTasks().subscribe({
      next: (list) => {
        this.tasks.set(list || []);
        this.loading.set(false);
      },
      error: () => {
        this.loading.set(false);
      }
    });
  }

  openCreateModal(): void {
    this.activeModal.set(true);
  }

  closeModal(): void {
    this.activeModal.set(false);
  }

  createTask(): void {
    const title = this.newTaskTitle().trim();
    if (!title) return;
    this.creating.set(true);

    this.taskRepo.createTask({
      title,
      description: this.newTaskDescription(),
      priority: this.newTaskPriority(),
      dueDate: this.newTaskDueDate()
    }).subscribe({
      next: (created) => {
        this.tasks.update(list => [created, ...list]);
        this.creating.set(false);
        this.closeModal();
        this.newTaskTitle.set('');
        this.newTaskDescription.set('');
        this.newTaskPriority.set('high');
        this.newTaskDueDate.set('');
      },
      error: (err) => {
        console.error('Failed to create goal task in backend:', err);
        this.creating.set(false);
      }
    });
  }

  updateStatus(task: GoalTask, nextStatus: GoalTaskStatus): void {
    this.taskRepo.updateTaskStatus(task.id, nextStatus).subscribe({
      next: (updated) => {
        this.tasks.update(list => list.map(t => t.id === task.id ? { ...t, status: nextStatus } : t));
      }
    });
  }

  deleteTask(id: string): void {
    this.taskRepo.deleteTask(id).subscribe({
      next: () => {
        this.tasks.update(list => list.filter(t => t.id !== id));
      }
    });
  }

  openReviewModal(task: GoalTask): void {
    this.reviewFeedback.set(task.reviewNotes || '');
    this.reviewModal.set(task);
  }

  closeReviewModal(): void {
    this.reviewModal.set(null);
  }

  submitMentorReview(): void {
    const t = this.reviewModal();
    const feedback = this.reviewFeedback().trim();
    if (!t || !feedback) return;

    this.taskRepo.reviewTask(t.id, feedback).subscribe({
      next: () => {
        this.tasks.update(list => list.map(item => item.id === t.id ? { ...item, reviewNotes: feedback, status: 'done' } : item));
        this.closeReviewModal();
      }
    });
  }
}

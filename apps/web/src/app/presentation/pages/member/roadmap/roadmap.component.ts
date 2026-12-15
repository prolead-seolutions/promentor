import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { GoalTaskRepository } from '@core/domain/repositories/goal-task.repository';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { UserRepository } from '@core/domain/repositories/user.repository';
import { GoalTask, GoalTaskStatus } from '@core/domain/models/goal-task.model';
import { MentorshipSession } from '@core/domain/models/session.model';
import { UserProfile } from '@core/domain/models/user.model';
import { AppStore } from '@presentation/state/app.store';
import { CoachStatusService } from '@core/infrastructure/services/coach-status.service';

@Component({
  selector: 'app-roadmap',
  standalone: true,
  imports: [CommonModule, RouterLink, FormsModule],
  templateUrl: './roadmap.component.html',
  styleUrl: './roadmap.component.scss'
})
export class RoadmapComponent implements OnInit {
  private readonly goalTaskRepo = inject(GoalTaskRepository);
  private readonly sessionRepo = inject(SessionRepository);
  private readonly userRepo = inject(UserRepository);
  private readonly store = inject(AppStore);
  readonly coachStatus = inject(CoachStatusService);

  readonly tasks = signal<GoalTask[]>([]);
  readonly sessions = signal<MentorshipSession[]>([]);
  readonly profile = signal<UserProfile | null>(null);
  readonly loading = signal<boolean>(true);

  newTaskTitle = '';
  addingTask = false;

  readonly targetRole = computed(() => {
    const prof = this.profile();
    if (prof?.title && !prof.title.toLowerCase().includes('member') && !prof.title.toLowerCase().includes('mentee')) {
      return prof.title;
    }
    return 'Engineering Director';
  });

  readonly milestoneProgress = computed(() => {
    const list = this.tasks();
    if (!list.length) return 0;
    const done = list.filter(t => t.status === 'done').length;
    return Math.round((done / list.length) * 100);
  });

  readonly nextSession = computed(() => {
    const active = this.sessions().filter(s => s.status === 'scheduled' || s.status === 'confirmed');
    return active.length > 0 ? active[0] : null;
  });

  readonly mentorName = computed(() => {
    const ns = this.nextSession();
    return ns?.mentorName || '';
  });

  readonly mentorAvatar = computed(() => {
    const ns = this.nextSession();
    return ns?.mentorAvatar || '';
  });

  readonly nextSessionTime = computed(() => {
    const ns = this.nextSession();
    if (!ns) return '';
    const dStr = ns.date || 'Upcoming';
    const tStr = ns.time || '';
    return `${dStr} at ${tStr}`.trim();
  });

  // Real database-driven milestones
  readonly foundationMilestones = computed(() => {
    return this.tasks().filter(t => t.status === 'done');
  });

  readonly activeMilestones = computed(() => {
    return this.tasks().filter(t => t.status !== 'done');
  });

  ngOnInit(): void {
    this.loadData();
  }

  loadData(): void {
    this.loading.set(true);

    this.goalTaskRepo.listTasks().subscribe({
      next: (tasks) => {
        this.tasks.set(tasks || []);
        this.loading.set(false);
      },
      error: (err) => {
        console.error('Failed to load tasks from DB:', err);
        this.loading.set(false);
      }
    });

    this.sessionRepo.getSessions().subscribe({
      next: (sess) => {
        this.sessions.set(sess || []);
      },
      error: (err) => console.error('Failed to load sessions from DB:', err)
    });

    this.userRepo.getProfile().subscribe({
      next: (prof) => {
        this.profile.set(prof);
      },
      error: (err) => console.error('Failed to load profile from DB:', err)
    });
  }

  toggleTask(task: GoalTask): void {
    const newStatus: GoalTaskStatus = task.status === 'done' ? 'todo' : 'done';
    this.goalTaskRepo.updateTaskStatus(task.id, newStatus).subscribe({
      next: () => {
        this.tasks.update(list =>
          list.map(t => t.id === task.id ? { ...t, status: newStatus } : t)
        );
      },
      error: (err) => console.error('Failed to update task status in DB:', err)
    });
  }

  addTask(): void {
    const title = this.newTaskTitle.trim();
    if (!title) return;
    this.newTaskTitle = '';
    this.addingTask = true;

    this.goalTaskRepo.createTask({
      title,
      description: 'Career roadmap deliverable',
      priority: 'high'
    }).subscribe({
      next: (task) => {
        this.tasks.update(list => [task, ...list]);
        this.addingTask = false;
      },
      error: (err) => {
        console.error('Failed to create task in backend:', err);
        this.addingTask = false;
      }
    });
  }

  deleteTask(taskId: string, event: Event): void {
    event.stopPropagation();
    event.preventDefault();
    this.goalTaskRepo.deleteTask(taskId).subscribe({
      next: () => {
        this.tasks.update(list => list.filter(t => t.id !== taskId));
      },
      error: (err) => console.error('Failed to delete task from DB:', err)
    });
  }
}

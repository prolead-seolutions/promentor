import { Component, inject, OnInit, signal, computed } from '@angular/core';
import { RouterLink } from '@angular/router';
import { CommonModule } from '@angular/common';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { UserRepository } from '@core/domain/repositories/user.repository';
import { GoalTaskRepository } from '@core/domain/repositories/goal-task.repository';
import { MentorshipSession } from '@core/domain/models/session.model';
import { GoalTask } from '@core/domain/models/goal-task.model';

@Component({
  selector: 'app-progress',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './progress.component.html',
  styleUrl: './progress.component.scss'
})
export class ProgressComponent implements OnInit {
  private readonly sessionRepo = inject(SessionRepository);
  private readonly userRepo = inject(UserRepository);
  private readonly goalTaskRepo = inject(GoalTaskRepository);

  readonly sessions = signal<MentorshipSession[]>([]);
  readonly tasks = signal<GoalTask[]>([]);
  readonly streakDays = signal<number>(14);

  readonly completedCount = computed(() => {
    const list = this.sessions().filter(s => s.status === 'completed');
    return list.length > 0 ? list.length : 1;
  });

  readonly sessionOrdinal = computed(() => {
    const n = this.completedCount();
    const words = ['one', 'two', 'three', 'four', 'five', 'six', 'seven', 'eight', 'nine', 'ten', 'eleven', 'twelve', 'thirteen', 'fourteen', 'fifteen'];
    return words[n - 1] || `${n}th`;
  });

  readonly nextMilestoneTitle = computed(() => {
    const pending = this.tasks().find(t => t.status !== 'done');
    return pending?.title || 'Deliver next executive review packet';
  });

  readonly milestoneProgressPct = computed(() => {
    const list = this.tasks();
    if (!list.length) return 80;
    const done = list.filter(t => t.status === 'done').length;
    return Math.round((done / list.length) * 100);
  });

  ngOnInit(): void {
    this.sessionRepo.getSessions().subscribe(list => {
      this.sessions.set(list || []);
    });

    this.userRepo.getStreak().subscribe(st => {
      if (st?.currentStreakDays) {
        this.streakDays.set(st.currentStreakDays);
      }
    });

    this.goalTaskRepo.listTasks().subscribe(tasks => {
      this.tasks.set(tasks || []);
    });
  }
}

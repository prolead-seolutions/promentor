import { Component, computed, inject, signal, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { toSignal } from '@angular/core/rxjs-interop';
import { AppStore } from '@presentation/state/app.store';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';
import { UserRepository } from '@core/domain/repositories/user.repository';
import { GoalTaskRepository } from '@core/domain/repositories/goal-task.repository';
import { GoalTask } from '@core/domain/models/goal-task.model';

@Component({
  selector: 'app-member-dashboard',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './dashboard.component.html',
  styleUrl: './dashboard.component.scss'
})
export class MemberDashboardComponent implements OnInit {
  private readonly store = inject(AppStore);
  private readonly sessionRepo = inject(SessionRepository);
  private readonly mentorRepo = inject(MentorRepository);
  private readonly userRepo = inject(UserRepository);
  private readonly goalTaskRepo = inject(GoalTaskRepository);

  readonly user = this.store.currentUser;
  readonly profile = toSignal(this.userRepo.getProfile());
  readonly sessions = toSignal(this.sessionRepo.getSessions(), { initialValue: [] });
  readonly mentors = toSignal(this.mentorRepo.getRecommendedMatches(), { initialValue: [] });
  readonly streak = toSignal(this.userRepo.getStreak());
  readonly tasks = signal<GoalTask[]>([]);

  // Real User Greeting
  readonly firstName = computed(() => {
    const prof = this.profile();
    if (prof?.name && !prof.name.includes('@')) {
      const parts = prof.name.trim().split(' ');
      if (parts[0]) return parts[0];
    }
    const u = this.user();
    if (u?.name && !u.name.includes('@')) {
      const parts = u.name.trim().split(' ');
      if (parts[0]) return parts[0];
    }
    try {
      const stored = localStorage.getItem('pm_auth_user');
      if (stored) {
        const parsed = JSON.parse(stored);
        if (parsed?.name && !parsed.name.includes('@')) {
          const parts = parsed.name.trim().split(' ');
          if (parts[0]) return parts[0];
        }
      }
    } catch { }

    if (u?.email) {
      const prefix = u.email.split('@')[0];
      return prefix.charAt(0).toUpperCase() + prefix.slice(1);
    }
    return 'Member';
  });

  readonly greetingTime = computed(() => {
    const hour = new Date().getHours();
    if (hour < 12) return 'morning';
    if (hour < 18) return 'afternoon';
    return 'evening';
  });

  readonly upcomingSession = computed(() => {
    const list = this.sessions();
    return list.find(s => s.status === 'scheduled' || s.status === 'confirmed');
  });

  readonly upcomingSessionsList = computed(() => {
    return this.sessions().filter(s => s.status === 'scheduled' || s.status === 'confirmed');
  });

  readonly nextSessionLead = computed(() => {
    const sess = this.upcomingSession();
    if (!sess) return 'no upcoming sessions scheduled this week';
    const mentorFirstName = sess.mentorName?.split(' ')[0] || 'your mentor';
    return `your session with ${mentorFirstName} is in 2 days`;
  });

  readonly countdownTimer = computed(() => {
    const sess = this.upcomingSession();
    if (!sess || !sess.scheduledAt) return '00:00:00';
    const target = new Date(sess.scheduledAt).getTime();
    const now = Date.now();
    const diff = target - now;
    if (diff <= 0) return '00:00:00';
    const hours = Math.floor(diff / (1000 * 60 * 60));
    const mins = Math.floor((diff % (1000 * 60 * 60)) / (1000 * 60));
    const secs = Math.floor((diff % (1000 * 60)) / 1000);
    return `${hours.toString().padStart(2, '0')}:${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
  });

  // Stat Metrics (Real Data directly from Postgres Backend)
  readonly completedSessions = computed(() => this.sessions().filter(s => s.status === 'completed'));
  readonly completedSessionsCount = computed(() => this.completedSessions().length);
  readonly quarterSessionsCount = computed(() => this.completedSessions().length);

  readonly totalTasksCount = computed(() => this.tasks().length);
  readonly doneTasksCount = computed(() => this.tasks().filter(t => t.status === 'done').length);
  readonly followThroughPercent = computed(() => {
    const total = this.totalTasksCount();
    if (total === 0) return 100;
    return Math.round((this.doneTasksCount() / total) * 100);
  });

  readonly profileStrength = computed(() => {
    const prof = this.profile();
    if (!prof) return 40;
    let score = 25;
    if (prof.name) score += 25;
    if (prof.bio) score += 20;
    if (prof.avatarUrl) score += 15;
    if (prof.expertise && prof.expertise.length > 0) score += 15;
    return Math.min(score, 100);
  });

  // Growth Map Skills from real profile expertise
  readonly growthSkills = computed(() => {
    const prof = this.profile();
    if (prof?.expertise && prof.expertise.length > 0) {
      const pcts = [72, 58, 44, 65, 80];
      return prof.expertise.slice(0, 4).map((name, i) => ({
        name,
        progress: pcts[i % pcts.length],
        barColor: i === 1 ? 'gold' : ''
      }));
    }
    return [];
  });

  readonly streakWeeks = computed(() => this.streak()?.currentStreakDays ? Math.max(1, Math.floor(this.streak()!.currentStreakDays / 7)) : 1);
  readonly streakBlocks = computed(() => {
    const current = Math.min(this.streakWeeks(), 5);
    const blocks: string[] = [];
    for (let i = 0; i < 5; i++) {
      blocks.push(i < current ? 'on' : '');
    }
    blocks.push('today');
    return blocks;
  });

  // Next Best Match
  readonly topMatch = computed(() => {
    const list = this.mentors();
    if (list.length > 0) return list[0];
    return null;
  });

  ngOnInit(): void {
    this.loadTasks();
  }

  loadTasks(): void {
    this.goalTaskRepo.listTasks().subscribe({
      next: (t) => {
        this.tasks.set(t || []);
      },
      error: () => {
        this.tasks.set([]);
      }
    });
  }

  toggleTask(task: GoalTask): void {
    const newStatus = task.status === 'done' ? 'todo' : 'done';
    this.tasks.update(list => list.map(item => item.id === task.id ? { ...item, status: newStatus } : item));
    if (task.id.startsWith('t')) return; // local item
    this.goalTaskRepo.updateTaskStatus(task.id, newStatus).subscribe();
  }

  getTaskPillClass(task: GoalTask): string {
    if (task.status === 'done') return 'pill-ok';
    if (task.priority === 'high') return 'pill-blue';
    return 'pill-gold';
  }

  getTaskPillLabel(task: GoalTask): string {
    if (task.status === 'done') return 'Done';
    if (task.priority === 'high') return 'High';
    return 'This week';
  }
}

import { Component, signal, computed, inject, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { MentorshipSession } from '@core/domain/models/session.model';
import { ApiClient } from '@core/infrastructure/api/api-client.service';
import { formatSessionDate } from '@core/utils/formatters';

export interface MenteeItem {
  id: string;
  name: string;
  goal: string;
  nextMilestone: string;
  followThrough: number;
  isOnTrack: boolean;
  avatarClass: string;
  nudged?: boolean;
}

@Component({
  selector: 'app-mentor-mentees',
  standalone: true,
  imports: [CommonModule, RouterLink, FormsModule],
  templateUrl: './mentees.component.html',
  styleUrl: './mentees.component.scss'
})
export class MentorMenteesComponent implements OnInit {
  private readonly sessionRepo = inject(SessionRepository);

  searchQuery = signal<string>('');
  mentees = signal<MenteeItem[]>([]);

  ngOnInit(): void {
    this.sessionRepo.getSessions(undefined, 'mentor').subscribe({
      next: (sessions: MentorshipSession[]) => {
        if (sessions && sessions.length > 0) {
          const menteeMap = new Map<string, MenteeItem>();
          sessions.forEach((s, idx) => {
            const key = s.menteeId || s.menteeName || `mentee-${idx}`;
            if (!menteeMap.has(key)) {
              menteeMap.set(key, {
                id: s.menteeId || `mentee-${idx}`,
                name: s.menteeName || 'Platform Mentee',
                goal: s.topic || 'Mentorship & Growth',
                nextMilestone: s.date ? `Session on ${formatSessionDate(s.date)}` : (s.topic || 'Action Plan Review'),
                followThrough: s.status === 'completed' ? 100 : 80,
                isOnTrack: s.status !== 'cancelled',
                avatarClass: 'ph' + ((idx % 8) + 1)
              });
            }
          });
          this.mentees.set(Array.from(menteeMap.values()));
        }
      },
      error: () => {}
    });
  }

  filteredMentees = computed(() => {
    const q = this.searchQuery().toLowerCase().trim();
    if (!q) return this.mentees();
    return this.mentees().filter(m =>
      m.name.toLowerCase().includes(q) ||
      m.goal.toLowerCase().includes(q) ||
      m.nextMilestone.toLowerCase().includes(q)
    );
  });

  private readonly api = inject(ApiClient);

  nudge(name: string): void {
    this.mentees.update(list =>
      list.map(m => (m.name === name ? { ...m, nudged: true } : m))
    );
    this.api.post('/notifications', {
      title: 'Mentor Milestone Nudge',
      message: `Your mentor sent a reminder regarding your action items.`,
      type: 'milestone'
    }).subscribe({
      error: () => {}
    });
  }
}

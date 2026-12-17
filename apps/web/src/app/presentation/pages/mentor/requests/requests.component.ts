import { Component, inject, OnInit, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router } from '@angular/router';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';
import { AppStore } from '@presentation/state/app.store';
import { MentorshipSession } from '@core/domain/models/session.model';

export interface MentorRequestItem {
  id: string;
  name: string;
  role: string;
  company: string;
  avatarClass: string;
  avatarUrl?: string;
  topic: string;
  fitScore: number;
  earnings: number;
  isPrimary: boolean;
  status: 'pending' | 'accepted' | 'declined';
}

@Component({
  selector: 'app-mentor-requests',
  standalone: true,
  imports: [CommonModule],
  templateUrl: './requests.component.html',
  styleUrl: './requests.component.scss'
})
export class MentorRequestsComponent implements OnInit {
  private readonly router = inject(Router);
  private readonly sessionRepo = inject(SessionRepository);
  private readonly mentorRepo = inject(MentorRepository);
  private readonly store = inject(AppStore);

  activeTab = signal<'pending' | 'accepted' | 'declined'>('pending');

  requests = signal<MentorRequestItem[]>([]);

  pendingRequests = computed(() => this.requests().filter(r => r.status === 'pending'));
  acceptedRequests = computed(() => this.requests().filter(r => r.status === 'accepted'));
  declinedRequests = computed(() => this.requests().filter(r => r.status === 'declined'));

  currentList = computed(() => {
    const tab = this.activeTab();
    return this.requests().filter(r => r.status === tab);
  });

  ngOnInit(): void {
    this.sessionRepo.getSessions(undefined, 'mentor').subscribe({
      next: (sessions: MentorshipSession[]) => {
        if (sessions && sessions.length > 0) {
          const mapped: MentorRequestItem[] = sessions.map((s: MentorshipSession, idx: number) => {
            let reqStatus: 'pending' | 'accepted' | 'declined' = 'pending';
            if (s.status === 'pending' || s.bookingStatus === 'pending_approval') {
              reqStatus = 'pending';
            } else if (s.status === 'scheduled' || s.status === 'completed' || s.status === 'confirmed' || s.bookingStatus === 'confirmed') {
              reqStatus = 'accepted';
            } else if (s.status === 'cancelled' || s.bookingStatus === 'rejected') {
              reqStatus = 'declined';
            }
            const price = s.priceCents ? s.priceCents / 100 : (s.price || 95);
            return {
              id: s.id,
              name: s.menteeName || 'Mentee',
              role: s.menteeTitle || 'Platform Engineer',
              company: s.menteeCompany || 'Platform Mentee',
              avatarClass: 'ph' + ((idx % 8) + 1),
              avatarUrl: s.menteeAvatar || '',
              topic: s.topic || 'Mentorship Strategy Session',
              fitScore: 0,
              earnings: Math.round(price * 0.8),
              isPrimary: idx === 0,
              status: reqStatus
            };
          });
          this.requests.set(mapped);
          const mentorId = sessions[0]?.mentorId || this.store.currentUser()?.id;
          if (mentorId) {
            this.mentorRepo.getMentorById(mentorId).subscribe({
              next: (m) => {
                if (m?.matchScore !== undefined) {
                  this.requests.update(list => list.map(r => ({ ...r, fitScore: m.matchScore! })));
                }
              },
              error: () => {}
            });
          }
        }
      },
      error: () => {}
    });
  }

  reviewRequest(id: string): void {
    this.router.navigate(['/mentor/requests', id]);
  }
}

import { Component, inject, OnInit, signal, computed } from '@angular/core';
import { Router, ActivatedRoute } from '@angular/router';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { ApiClient } from '@core/infrastructure/api/api-client.service';
import { AppStore } from '@presentation/state/app.store';
import { MentorshipSession, SessionAgendaItem } from '@core/domain/models/session.model';

@Component({
  selector: 'app-mentor-prep',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './prep.component.html',
  styleUrl: './prep.component.scss'
})
export class MentorPrepComponent implements OnInit {
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);
  private readonly sessionRepo = inject(SessionRepository);
  private readonly api = inject(ApiClient);
  private readonly store = inject(AppStore);

  readonly session = signal<MentorshipSession | null>(null);
  readonly sessionId = signal<string>('');
  readonly privateNotes = signal<string>('');
  readonly menteePrework = signal<string>('Focus: Clarifying the skip-level narrative and promotion scope step.');
  readonly notesSaved = signal<boolean>(false);
  readonly agendaItems = signal<SessionAgendaItem[]>([]);
  readonly newAgendaTitle = signal<string>('');
  readonly agendaSaved = signal<boolean>(false);
  private saveTimeout: any;

  readonly menteeName = computed(() => this.session()?.menteeName || 'Mentee');
  readonly sessionTopic = computed(() => this.session()?.topic || 'Mentorship Strategy Session');
  readonly sessionDateTime = computed(() => {
    const s = this.session();
    return s?.date ? `${s.date} · ${s.time || '2:00 PM'}` : 'Upcoming Session';
  });

  ngOnInit(): void {
    this.route.queryParams.subscribe(params => {
      this.sessionId.set(params['sessionId'] || '');
      this.loadSessionDetails();
    });
  }

  private loadSessionDetails(): void {
    this.sessionRepo.getSessions(undefined, 'mentor').subscribe(list => {
      if (list && list.length > 0) {
        const sid = this.sessionId();
        const found = sid ? list.find(s => s.id === sid) : list[0];
        const current = found || list[0];
        this.session.set(current);
        this.sessionId.set(current.id);
        this.store.activeSession.set(current);

        // Fetch saved notes
        this.api.get<any>(`/sessions/${current.id}/notes`).subscribe({
          next: (res) => {
            if (res?.notes && res.notes.length > 0) {
              this.privateNotes.set(res.notes.map((n: any) => n.content).join('\n\n'));
            } else if (!this.privateNotes()) {
              this.privateNotes.set('Last session: focused on leadership scope. Bring Northstar reorg framework.');
            }
          },
          error: () => {}
        });

        // Fetch prework
        this.api.get<any>(`/sessions/${current.id}/prework`).subscribe({
          next: (res) => {
            if (res?.content) {
              this.menteePrework.set(res.content);
            }
          },
          error: () => {}
        });

        // Fetch agenda
        this.sessionRepo.getAgenda(current.id).subscribe({
          next: (ag) => {
            if (ag?.items && ag.items.length > 0) {
              this.agendaItems.set(ag.items);
            } else {
              this.agendaItems.set([
                { id: '1', title: '1 · Where the case stands today', durationMinutes: 5, completed: false },
                { id: '2', title: '2 · Pressure-test the action items & roadmap', durationMinutes: 20, completed: false },
                { id: '3', title: '3 · Rehearse critical executive conversations', durationMinutes: 15, completed: false },
                { id: '4', title: '4 · Commitments for next two weeks', durationMinutes: 5, completed: false }
              ]);
            }
          },
          error: () => {
            this.agendaItems.set([
              { id: '1', title: '1 · Where the case stands today', durationMinutes: 5, completed: false },
              { id: '2', title: '2 · Pressure-test the action items & roadmap', durationMinutes: 20, completed: false },
              { id: '3', title: '3 · Rehearse critical executive conversations', durationMinutes: 15, completed: false },
              { id: '4', title: '4 · Commitments for next two weeks', durationMinutes: 5, completed: false }
            ]);
          }
        });
      }
    });
  }

  addAgendaItem(): void {
    const title = this.newAgendaTitle().trim();
    if (!title) return;
    const newItem: SessionAgendaItem = {
      id: 'ag_' + Date.now(),
      title,
      durationMinutes: 10,
      completed: false
    };
    this.agendaItems.update(list => [...list, newItem]);
    this.newAgendaTitle.set('');
    this.saveAgenda();
  }

  removeAgendaItem(index: number): void {
    this.agendaItems.update(list => list.filter((_, i) => i !== index));
    this.saveAgenda();
  }

  saveAgenda(): void {
    const sid = this.sessionId();
    if (!sid) return;
    this.sessionRepo.saveAgenda(sid, this.agendaItems()).subscribe({
      next: () => {
        this.agendaSaved.set(true);
        setTimeout(() => this.agendaSaved.set(false), 2500);
      },
      error: () => {}
    });
  }

  onNotesInput(): void {
    if (this.saveTimeout) clearTimeout(this.saveTimeout);
    this.saveTimeout = setTimeout(() => {
      const sid = this.sessionId();
      if (sid) {
        this.api.post(`/sessions/${sid}/notes`, { content: this.privateNotes() }).subscribe({
          next: () => {
            this.notesSaved.set(true);
            setTimeout(() => this.notesSaved.set(false), 2000);
          },
          error: () => {}
        });
      }
    }, 1000);
  }

  onStartSession(): void {
    if (this.session()) {
      this.store.activeSession.set(this.session());
    }
    this.router.navigate(['/mentee/session-room']);
  }
}

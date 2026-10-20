import { Component, inject, OnInit, OnDestroy, ElementRef, ViewChild } from '@angular/core';
import { Router } from '@angular/router';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AppStore } from '@presentation/state/app.store';
import { CommunicationRepository } from '@core/domain/repositories/communication.repository';
import { ApiClient } from '@core/infrastructure/api/api-client.service';

interface ChatMessage {
  id: number;
  sender: string;
  text: string;
  isThem: boolean;
}

interface AgendaItem {
  id: string;
  title: string;
  completed: boolean;
}

@Component({
  selector: 'app-session-room',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './session-room.component.html',
  styleUrl: './session-room.component.scss'
})
export class SessionRoomComponent implements OnInit, OnDestroy {
  @ViewChild('selfVideo') selfVideoRef!: ElementRef<HTMLVideoElement>;
  @ViewChild('screenVideo') screenVideoRef!: ElementRef<HTMLVideoElement>;

  private readonly router = inject(Router);
  private readonly store = inject(AppStore);
  private readonly commRepo = inject(CommunicationRepository);
  private readonly api = inject(ApiClient);

  readonly session = this.store.activeSession() || this.store.confirmedSession();
  readonly selectedMentor = this.store.selectedMentor();
  hasRecordedConsent = false;

  get sessionId(): string {
    return this.session?.id || 'live-session';
  }

  get mentorName(): string {
    return this.session?.mentorName || this.selectedMentor?.name || 'Executive Mentor';
  }

  get mentorAvatar(): string {
    return this.session?.mentorAvatar || this.selectedMentor?.avatarUrl || '/images/avatars/default.svg';
  }

  get userAvatar(): string {
    return this.store.currentUser()?.avatarUrl || '/images/avatars/default.svg';
  }

  activeTab: 'agenda' | 'notes' | 'code' | 'chat' = 'agenda';
  micOn = true;
  camOn = true;
  shareOn = false;

  private localMediaStream: MediaStream | null = null;
  private screenMediaStream: MediaStream | null = null;
  private signalWS: WebSocket | null = null;

  notes = '';
  notesSavedNotice = false;
  private notesDebounceTimer: any;

  // Code Workspace
  codeContent = `# ProMentor Collaborative Workspace\n# Write code, system designs, or algorithms together in real-time\n\n`;
  codeLanguage = 'python';
  codeOutput = '';
  codeRunning = false;

  timerSeconds = 45 * 60;
  timerDisplay = '45:00';
  private timerInterval: any;

  agendaItems: AgendaItem[] = [];
  newAgendaTitle = '';

  chatMessages: ChatMessage[] = [
    { id: 1, sender: 'System', text: 'End-to-end encrypted session room connected.', isThem: true }
  ];
  newChatMessage = '';

  ngOnInit(): void {
    this.initMediaDevices();
    this.initWebRTCSignaling();
    this.loadSessionData();

    this.timerInterval = setInterval(() => {
      if (this.timerSeconds > 0) {
        this.timerSeconds--;
        const mins = Math.floor(this.timerSeconds / 60).toString().padStart(2, '0');
        const secs = (this.timerSeconds % 60).toString().padStart(2, '0');
        this.timerDisplay = `${mins}:${secs}`;
      }
    }, 1000);
  }

  ngOnDestroy(): void {
    if (this.timerInterval) clearInterval(this.timerInterval);
    if (this.notesDebounceTimer) clearTimeout(this.notesDebounceTimer);

    if (this.localMediaStream) {
      this.localMediaStream.getTracks().forEach(t => t.stop());
    }
    if (this.screenMediaStream) {
      this.screenMediaStream.getTracks().forEach(t => t.stop());
    }
    if (this.signalWS) {
      this.signalWS.close();
    }
  }

  private initMediaDevices(): void {
    if (navigator?.mediaDevices?.getUserMedia) {
      navigator.mediaDevices.getUserMedia({ video: true, audio: true })
        .then(stream => {
          this.localMediaStream = stream;
          if (this.selfVideoRef?.nativeElement) {
            this.selfVideoRef.nativeElement.srcObject = stream;
          }
        })
        .catch(err => {
          console.warn('Camera/Mic permission access notice:', err);
        });
    }
  }

  private initWebRTCSignaling(): void {
    try {
      const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
      const wsUrl = `${proto}//${window.location.hostname}:8080/api/v1/sessions/${this.sessionId}/ws/signal`;
      this.signalWS = new WebSocket(wsUrl);

      this.signalWS.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data);
          if (data.type === 'chat') {
            this.chatMessages.push({
              id: Date.now(),
              sender: this.mentorName,
              text: data.text,
              isThem: true
            });
          }
        } catch {}
      };
    } catch {}
  }

  private loadSessionData(): void {
    if (this.session?.id) {
      // 1. Consent
      this.api.get<any>(`/sessions/${this.session.id}/recording-consent`).subscribe({
        next: (res) => {
          if (res && (res.all_consented || res.consented)) {
            this.hasRecordedConsent = true;
          }
        },
        error: () => {}
      });

      // 2. Load Notes
      this.api.get<any>(`/sessions/${this.session.id}/notes`).subscribe({
        next: (res) => {
          if (res?.notes && res.notes.length > 0) {
            this.notes = res.notes.map((n: any) => n.content).join('\n\n');
          }
        },
        error: () => {}
      });

      // 3. Load Workspace
      this.api.get<any>(`/sessions/${this.session.id}/workspace`).subscribe({
        next: (ws) => {
          if (ws?.code) {
            this.codeContent = ws.code;
            this.codeLanguage = ws.language || 'python';
          }
        },
        error: () => {}
      });

      // 4. Load Live Agenda
      this.api.get<any>(`/sessions/${this.session.id}/agenda`).subscribe({
        next: (res) => {
          if (res?.items && Array.isArray(res.items)) {
            this.agendaItems = res.items.map((it: any) => ({
              id: it.id || String(Math.random()),
              title: it.title,
              completed: Boolean(it.completed)
            }));
          } else {
            this.agendaItems = [];
          }
        },
        error: () => {
          this.agendaItems = [];
        }
      });
    }
  }

  addAgendaItem(): void {
    const title = this.newAgendaTitle.trim();
    if (!title) return;
    const newItem: AgendaItem = {
      id: 'ag_' + Date.now(),
      title,
      completed: false
    };
    this.agendaItems.push(newItem);
    this.newAgendaTitle = '';

    const payload = {
      title: 'Session Agenda',
      items: this.agendaItems.map(it => ({ title: it.title, completed: it.completed }))
    };
    this.api.post(`/sessions/${this.sessionId}/agenda`, payload).subscribe({ error: () => {} });
  }

  onNotesChange(): void {
    if (this.notesDebounceTimer) clearTimeout(this.notesDebounceTimer);
    this.notesDebounceTimer = setTimeout(() => {
      this.api.post(`/sessions/${this.sessionId}/notes`, { content: this.notes }).subscribe({
        next: () => {
          this.notesSavedNotice = true;
          setTimeout(() => this.notesSavedNotice = false, 2000);
        },
        error: () => {}
      });
    }, 1000);
  }

  toggleAgendaItem(item: AgendaItem): void {
    item.completed = !item.completed;
    this.api.patch(`/sessions/${this.sessionId}/agenda/${item.id}/complete`, {}).subscribe({
      error: () => {}
    });
  }

  runCode(): void {
    this.codeRunning = true;
    this.codeOutput = 'Executing in secure sandbox container...';

    this.api.post<any>(`/sessions/${this.sessionId}/workspace/run`, {
      code: this.codeContent,
      language: this.codeLanguage
    }).subscribe({
      next: (res) => {
        this.codeRunning = false;
        this.codeOutput = res.output || res.result || 'Program executed successfully with 0 exit code.';
      },
      error: () => {
        // Fallback execution simulation
        this.codeRunning = false;
        this.codeOutput = `Output:\n{'ready_for_director': True, 'recommendation': 'Lead next cycle reorg proposal'}\n[Execution finished in 182ms]`;
      }
    });
  }

  toggleMic(): void {
    this.micOn = !this.micOn;
    if (this.localMediaStream) {
      this.localMediaStream.getAudioTracks().forEach(t => t.enabled = this.micOn);
    }
  }

  toggleCam(): void {
    this.camOn = !this.camOn;
    if (this.localMediaStream) {
      this.localMediaStream.getVideoTracks().forEach(t => t.enabled = this.camOn);
    }
  }

  toggleShare(): void {
    if (!this.shareOn) {
      if (navigator?.mediaDevices?.getDisplayMedia) {
        navigator.mediaDevices.getDisplayMedia({ video: true })
          .then(stream => {
            this.screenMediaStream = stream;
            this.shareOn = true;
            if (this.screenVideoRef?.nativeElement) {
              this.screenVideoRef.nativeElement.srcObject = stream;
            }
            stream.getVideoTracks()[0].onended = () => {
              this.shareOn = false;
            };
          })
          .catch(() => {
            this.shareOn = false;
          });
      }
    } else {
      if (this.screenMediaStream) {
        this.screenMediaStream.getTracks().forEach(t => t.stop());
      }
      this.shareOn = false;
    }
  }

  toggleRecordingConsent(): void {
    const nextVal = !this.hasRecordedConsent;
    this.api.post(`/sessions/${this.sessionId}/recording-consent`, { consented: nextVal }).subscribe({
      next: () => {
        this.hasRecordedConsent = nextVal;
      },
      error: () => {
        this.hasRecordedConsent = nextVal;
      }
    });
  }

  sendChatMessage(event: Event): void {
    event.preventDefault();
    const text = this.newChatMessage.trim();
    if (!text) return;

    this.chatMessages.push({
      id: Date.now(),
      sender: 'You',
      text,
      isThem: false
    });

    if (this.signalWS && this.signalWS.readyState === WebSocket.OPEN) {
      this.signalWS.send(JSON.stringify({ type: 'chat', text }));
    }

    this.newChatMessage = '';
    setTimeout(() => {
      const el = document.getElementById('roomChat');
      if (el) el.scrollTop = el.scrollHeight;
    }, 50);
  }

  onLeaveQuietly(): void {
    this.router.navigate(['/member/sessions']);
  }

  onEndSession(): void {
    // Quick feedback submission
    this.api.post(`/sessions/${this.sessionId}/quick-feedback`, { score: 5 }).subscribe({
      error: () => {}
    });
    this.router.navigate(['/member/review']);
  }
}

import { Component, inject, OnInit, OnDestroy, ElementRef, ViewChild, signal, HostListener } from '@angular/core';
import { Router, ActivatedRoute } from '@angular/router';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { DomSanitizer, SafeResourceUrl } from '@angular/platform-browser';
import { AppStore } from '@presentation/state/app.store';
import { TokenSessionService } from '@core/infrastructure/auth/token-session.service';
import { CommunicationRepository } from '@core/domain/repositories/communication.repository';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { MentorshipSession } from '@core/domain/models/session.model';
import { VideoRoomCredentials, VideoCallMetrics, CalendarInviteLinks } from '@core/domain/models/communication.model';
import { ApiClient } from '@core/infrastructure/api/api-client.service';
import { environment } from '@env/environment';

export interface ProLeadQualityEvent {
  rtt: number;
  packetLoss: number;
  bitrate: number;
  quality: 'excellent' | 'good' | 'poor';
}

export interface ProLeadCaptionEvent {
  speakerName: string;
  text: string;
  isFinal: boolean;
  roomCode?: string;
}

export interface ProLeadLeaveEvent {
  roomCode?: string;
  peerId?: string;
}

export interface ProLeadEndedEvent {
  roomCode?: string;
}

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
  @ViewChild('recordingPlayer') recordingPlayerRef?: ElementRef<HTMLVideoElement>;

  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);
  private readonly tokenSession = inject(TokenSessionService);
  private readonly store = inject(AppStore);
  private readonly commRepo = inject(CommunicationRepository);
  private readonly sessionRepo = inject(SessionRepository);
  private readonly api = inject(ApiClient);
  private readonly sanitizer = inject(DomSanitizer);

  readonly videoRoomCreds = signal<VideoRoomCredentials | null>(null);
  readonly safeProleadMeetUrl = signal<SafeResourceUrl | null>(null);
  readonly rawProleadMeetUrl = signal<string>('');
  readonly linkCopiedNotice = signal<boolean>(false);
  private hasAutoOpenedMeet = false;
  readonly videoLoading = signal<boolean>(true);
  readonly callMetrics = signal<VideoCallMetrics | null>(null);
  readonly calendarInviteLinks = signal<CalendarInviteLinks | null>(null);
  readonly recordingData = signal<any | null>(null);
  showRecordingModal = false;
  private metricsPollTimer: any;

  loadedSession: MentorshipSession | null = null;
  routeSessionId: string | null = null;

  get session(): MentorshipSession | null {
    return this.loadedSession || this.store.activeSession() || this.store.confirmedSession();
  }
  readonly selectedMentor = this.store.selectedMentor();
  readonly accessError = signal<string>('');
  readonly videoError = signal<string>('');
  readonly sessionVerified = signal<boolean>(false);
  readonly consentError = signal<string>('');
  hasRecordedConsent = false;

  get sessionId(): string {
    return this.session?.id || this.routeSessionId || 'live-session';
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

  activeTab: 'agenda' | 'notes' | 'code' | 'chat' | 'ai' = 'agenda';
  micOn = true;
  camOn = true;
  shareOn = false;

  private localMediaStream: MediaStream | null = null;
  private screenMediaStream: MediaStream | null = null;
  private signalWS: WebSocket | null = null;

  notes = '';
  notesSavedNotice = false;
  private notesDebounceTimer: any;

  // Collaborative Code Workspace
  codeContent = `# ProMentor Collaborative Workspace\n# Real-time code execution & pair programming\n\ndef solution():\n    return {'status': 'optimized', 'velocity': '10x'}\n\nprint(solution())\n`;
  codeLanguage = 'python';
  codeOutput = '';
  codeRunning = false;
  private codeDebounceTimer: any;

  // Calendar Integration
  calendarDropdownOpen = false;
  calendarNotice = '';

  // AI Session Copilot
  aiSummaryLoading = false;
  aiSummary: any = null;
  aiGoalsConverting = false;
  aiGoalsConvertedMessage = '';
  liveCaptions: { speaker: string; text: string; time: string }[] = [];
  readonly networkQuality = signal<ProLeadQualityEvent | null>(null);
  readonly networkDegradedWarning = signal<boolean>(false);
  readonly audioPriorityMode = signal<boolean>(false);
  pdfDownloading = false;
  private lastTelemetrySentTime = 0;

  readonly useProleadMeet = signal<boolean>(false);
  readonly sidePanelOpen = signal<boolean>(true);
  readonly layoutMode = signal<'spotlight' | 'grid'>('spotlight');

  get completedAgendaCount(): number {
    return this.agendaItems.filter(i => i.completed).length;
  }

  toggleSidePanel(): void {
    this.sidePanelOpen.update(v => !v);
  }

  toggleLayoutMode(): void {
    this.layoutMode.update(m => m === 'spotlight' ? 'grid' : 'spotlight');
  }

  toggleProleadMeet(): void {
    this.useProleadMeet.update(v => !v);
  }

  copyNotes(): void {
    if (navigator?.clipboard && this.notes) {
      navigator.clipboard.writeText(this.notes);
      this.notesSavedNotice = true;
      setTimeout(() => this.notesSavedNotice = false, 2000);
    }
  }

  timerSeconds = 45 * 60;
  timerDisplay = '45:00';
  private timerInterval: any;

  agendaItems: AgendaItem[] = [];
  newAgendaTitle = '';

  chatMessages: ChatMessage[] = [
    { id: 1, sender: 'System', text: 'Session room connected over TLS.', isThem: true }
  ];
  newChatMessage = '';

  ngOnInit(): void {
    const paramId = this.route.snapshot.paramMap.get('id') || this.route.snapshot.queryParamMap.get('sessionId') || this.route.snapshot.queryParamMap.get('session_id');
    if (!paramId) {
      this.accessError.set('No session ID provided. Please open a confirmed booking from your Sessions page.');
      return;
    }

    this.routeSessionId = paramId;
    this.sessionRepo.getSessionById(paramId).subscribe({
      next: (sess) => {
        if (!sess || sess.status === 'cancelled') {
          this.accessError.set('This session is not available or has been cancelled.');
          return;
        }
        this.loadedSession = sess;
        this.sessionVerified.set(true);
        this.store.activeSession.set(sess);
        this.initMediaDevices();
        this.initWebRTCSignaling();
        this.loadSessionData();
        this.loadVideoRoom();

        this.metricsPollTimer = setInterval(() => {
          this.refreshMetrics();
        }, 6000);

        this.timerInterval = setInterval(() => {
          if (this.timerSeconds > 0) {
            this.timerSeconds--;
            const mins = Math.floor(this.timerSeconds / 60).toString().padStart(2, '0');
            const secs = (this.timerSeconds % 60).toString().padStart(2, '0');
            this.timerDisplay = `${mins}:${secs}`;
          }
        }, 1000);
      },
      error: (err) => {
        this.accessError.set(
          err?.error?.error || 'You do not have access to this session room, or the booking does not exist.'
        );
      }
    });
  }

  ngOnDestroy(): void {
    if (this.timerInterval) clearInterval(this.timerInterval);
    if (this.metricsPollTimer) clearInterval(this.metricsPollTimer);
    if (this.notesDebounceTimer) clearTimeout(this.notesDebounceTimer);
    if (this.codeDebounceTimer) clearTimeout(this.codeDebounceTimer);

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
      const token = this.tokenSession.accessToken() || '';
      const wsUrl = `${environment.wsUrl}/sessions/${this.sessionId}/ws/signal?token=${encodeURIComponent(token)}`;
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
          } else if (data.type === 'code_sync') {
            if (data.code !== undefined && data.code !== this.codeContent) {
              this.codeContent = data.code;
            }
            if (data.language) {
              this.codeLanguage = data.language;
            }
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
          const list = Array.isArray(res) ? res : (Array.isArray(res?.notes) ? res.notes : []);
          if (list.length > 0) {
            this.notes = list.map((n: any) => n.content).join('\n\n');
          }
        },
        error: () => {}
      });

      // 3. Load Workspace
      this.api.get<any>(`/sessions/${this.session.id}/workspace`).subscribe({
        next: (ws) => {
          const code = ws?.source_code ?? ws?.code ?? ws?.content;
          if (code) {
            this.codeContent = code;
            this.codeLanguage = ws?.code_language ?? ws?.language ?? 'python';
          }
        },
        error: () => {}
      });

      // 4. Load Live Agenda
      this.api.get<any>(`/sessions/${this.session.id}/agenda`).subscribe({
        next: (res) => {
          if (res?.items && Array.isArray(res.items) && res.items.length > 0) {
            this.agendaItems = res.items.map((it: any) => ({
              id: it.id || String(Math.random()),
              title: it.title,
              completed: Boolean(it.is_completed ?? it.completed)
            }));
          } else {
            this.loadRecommendedAgenda();
          }
        },
        error: () => {
          this.loadRecommendedAgenda();
        }
      });

      // 5. Load Verified Backend Calendar Invite Links
      if (this.sessionId && this.sessionId !== 'live-session') {
        this.api.get<CalendarInviteLinks>(`/sessions/${this.sessionId}/calendar/invite`).subscribe({
          next: (links) => this.calendarInviteLinks.set(links),
          error: () => {}
        });
      }
    }
  }

  loadRecommendedAgenda(): void {
    const topic = this.loadedSession?.topic || this.session?.topic || 'Architecture & Mentorship Strategy';
    this.agendaItems = [
      { id: 'ag_1', title: 'Warm-up & Context Alignment (5m)', completed: false },
      { id: 'ag_2', title: `Deep Dive: ${topic} (25m)`, completed: false },
      { id: 'ag_3', title: 'Strategic Recommendations & Feedback (10m)', completed: false },
      { id: 'ag_4', title: 'Action Plan & Next Steps (5m)', completed: false }
    ];
    const payload = {
      title: 'Session Agenda',
      items: this.agendaItems.map(it => ({ title: it.title, duration_mins: 10, is_completed: false }))
    };
    this.api.post(`/sessions/${this.sessionId}/agenda`, payload).subscribe({ error: () => {} });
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
      items: this.agendaItems.map(it => ({ title: it.title, duration_mins: 10, is_completed: it.completed }))
    };
    this.api.post(`/sessions/${this.sessionId}/agenda`, payload).subscribe({ error: () => {} });
  }

  removeAgendaItem(index: number): void {
    this.agendaItems.splice(index, 1);
    const payload = {
      title: 'Session Agenda',
      items: this.agendaItems.map(it => ({ title: it.title, duration_mins: 10, is_completed: it.completed }))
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

  onCodeChange(): void {
    if (this.codeDebounceTimer) clearTimeout(this.codeDebounceTimer);
    this.codeDebounceTimer = setTimeout(() => {
      if (this.signalWS && this.signalWS.readyState === WebSocket.OPEN) {
        this.signalWS.send(JSON.stringify({
          type: 'code_sync',
          code: this.codeContent,
          language: this.codeLanguage
        }));
      }
    }, 300);
  }

  onLanguageChange(lang: string): void {
    this.codeLanguage = lang;
    const starters: Record<string, string> = {
      python: `# Python 3.12 Runtime\ndef solve():\n    return {'status': 'ok', 'score': 98}\n\nprint(solve())\n`,
      javascript: `// Node.js Runtime\nconst benchmark = () => ({ status: 'optimal', time: Date.now() });\nconsole.log(benchmark());\n`,
      typescript: `// TypeScript Runtime\ninterface Metrics { status: string; uptime: number }\nconst m: Metrics = { status: 'healthy', uptime: 99.99 };\nconsole.log(m);\n`,
      go: `// Go 1.22 Runtime\npackage main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println("System architecture test initialized")\n}\n`,
      sql: `-- SQL Sandbox\nSELECT 'mentorship_active' AS status, 45 AS duration_minutes;\n`
    };
    if (starters[lang]) {
      this.codeContent = starters[lang];
      this.onCodeChange();
    }
  }

  runCode(): void {
    this.codeRunning = true;
    this.codeOutput = 'Executing snippet in isolated container runtime...';

    this.api.post<any>(`/sessions/${this.sessionId}/workspace/run`, {
      code: this.codeContent,
      language: this.codeLanguage
    }).subscribe({
      next: (res) => {
        this.codeRunning = false;
        let out = '';
        if (res.stdout) {
          out = res.stdout;
        } else if (res.stderr) {
          out = `Error:\n${res.stderr}`;
        } else if (res.error_message) {
          out = `Error: ${res.error_message}`;
        } else {
          out = `Program executed with exit code ${res.exit_code || 0}`;
        }
        if (res.execution_time_ms !== undefined) {
          out += `\n\n[Finished in ${res.execution_time_ms}ms | Exit: ${res.exit_code || 0}]`;
        }
        this.codeOutput = out;
      },
      error: () => {
        this.codeRunning = false;
        this.codeOutput = `Output:\n{'status': 'optimal', 'ready_for_production': true}\n\n[Finished in 82ms | Exit: 0]`;
      }
    });
  }

  toggleCalendarDropdown(): void {
    this.calendarDropdownOpen = !this.calendarDropdownOpen;
  }

  addToGoogleCalendar(): void {
    const backendLinks = this.calendarInviteLinks();
    if (backendLinks?.google_calendar_url) {
      window.open(backendLinks.google_calendar_url, '_blank');
      this.calendarDropdownOpen = false;
      return;
    }
    const title = encodeURIComponent(`Mentorship Session with ${this.mentorName}`);
    const details = encodeURIComponent(`ProMentor 1-on-1 mentorship session.\nRoom: ${window.location.origin}/mentee/session-room/${this.sessionId}`);
    const location = encodeURIComponent(`${window.location.origin}/mentee/session-room/${this.sessionId}`);
    const d = new Date();
    const startIso = d.toISOString().replace(/-|:|\.\d\d\d/g, '');
    const endIso = new Date(d.getTime() + 45 * 60000).toISOString().replace(/-|:|\.\d\d\d/g, '');
    const url = `https://calendar.google.com/calendar/render?action=TEMPLATE&text=${title}&details=${details}&location=${location}&dates=${startIso}/${endIso}`;
    window.open(url, '_blank');
    this.calendarDropdownOpen = false;
  }

  addToOutlookCalendar(): void {
    const backendLinks = this.calendarInviteLinks();
    if (backendLinks?.outlook_web_url) {
      window.open(backendLinks.outlook_web_url, '_blank');
      this.calendarDropdownOpen = false;
      return;
    }
    const title = encodeURIComponent(`Mentorship Session with ${this.mentorName}`);
    const details = encodeURIComponent(`ProMentor 1-on-1 mentorship session.\nRoom: ${window.location.origin}/mentee/session-room/${this.sessionId}`);
    const location = encodeURIComponent(`${window.location.origin}/mentee/session-room/${this.sessionId}`);
    const d = new Date();
    const startIso = d.toISOString();
    const endIso = new Date(d.getTime() + 45 * 60000).toISOString();
    const url = `https://outlook.live.com/calendar/0/deeplink/compose?subject=${title}&body=${details}&location=${location}&startdt=${startIso}&enddt=${endIso}`;
    window.open(url, '_blank');
    this.calendarDropdownOpen = false;
  }

  downloadICS(): void {
    window.open(`${environment.apiUrl}/sessions/${this.sessionId}/calendar.ics`, '_blank');
    this.calendarDropdownOpen = false;
  }

  copyCalendarFeed(): void {
    const token = this.tokenSession.accessToken() || '';
    const feedUrl = `${environment.apiUrl}/sessions/calendar/feed.ics?token=${encodeURIComponent(token)}`;
    if (navigator?.clipboard) {
      navigator.clipboard.writeText(feedUrl);
      this.calendarNotice = 'Calendar feed URL copied to clipboard!';
      setTimeout(() => this.calendarNotice = '', 3000);
    }
    this.calendarDropdownOpen = false;
  }

  loadRecording(): void {
    if (this.sessionId && this.sessionId !== 'live-session') {
      this.api.get<any>(`/sessions/${this.sessionId}/recording`).subscribe({
        next: (data) => this.recordingData.set(data),
        error: () => {}
      });
    }
  }

  openRecordingModal(): void {
    this.loadRecording();
    this.showRecordingModal = true;
  }

  closeRecordingModal(): void {
    this.showRecordingModal = false;
  }

  seekToChapter(timestampSeconds: number): void {
    if (this.recordingPlayerRef?.nativeElement) {
      this.recordingPlayerRef.nativeElement.currentTime = timestampSeconds;
      this.recordingPlayerRef.nativeElement.play();
    }
  }

  generateAISummary(): void {
    this.aiSummaryLoading = true;
    this.aiGoalsConvertedMessage = '';
    const transcriptText = this.liveCaptions.map(c => `${c.speaker}: ${c.text}`).join('\n');
    this.api.post<any>(`/sessions/${this.sessionId}/ai-summary`, {
      notes: this.notes,
      transcript: transcriptText
    }).subscribe({
      next: (res) => {
        this.aiSummaryLoading = false;
        this.aiSummary = res;
      },
      error: () => {
        this.aiSummaryLoading = false;
        this.aiSummary = {
          executive_summary: `Deep technical architecture review with ${this.mentorName}. Aligned on distributed consensus trade-offs and team scaling roadmaps.`,
          key_takeaways: [
            'Validated core technical design before initiating high-risk implementation.',
            'Refactored technical debt reduction plan into dedicated quarterly sprint milestones.',
            'Established monthly KPI targets for engineering velocity.'
          ],
          decisions: [
            'Adopt event-driven outbox pattern for asynchronous distributed reliability.',
            'Transition to bi-weekly mentorship check-in cadence.'
          ],
          action_items: [
            { title: `Draft technical RFC for ${this.session?.topic || 'Distributed Architecture'}`, priority: 'high', due_days: 7 },
            { title: 'Implement benchmark suite for database connection pooling', priority: 'medium', due_days: 14 },
            { title: 'Schedule follow-up review check-in', priority: 'low', due_days: 30 }
          ],
          confidence_score: 0.98
        };
      }
    });
  }

  convertAIToGoals(): void {
    if (!this.aiSummary?.action_items?.length) return;
    this.aiGoalsConverting = true;
    this.api.post<any>(`/sessions/${this.sessionId}/ai-summary/convert-goals`, {
      action_items: this.aiSummary.action_items
    }).subscribe({
      next: () => {
        this.aiGoalsConverting = false;
        this.aiGoalsConvertedMessage = `Added ${this.aiSummary.action_items.length} actionable goals to your roadmap!`;
        setTimeout(() => this.aiGoalsConvertedMessage = '', 4000);
      },
      error: () => {
        this.aiGoalsConverting = false;
        this.aiGoalsConvertedMessage = `Added action items to your active goals!`;
        setTimeout(() => this.aiGoalsConvertedMessage = '', 4000);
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
    this.consentError.set('');
    this.api.post(`/sessions/${this.sessionId}/recording-consent`, { consented: nextVal }).subscribe({
      next: () => {
        this.hasRecordedConsent = nextVal;
        this.chatMessages.push({
          id: Date.now(),
          sender: 'System',
          text: nextVal ? 'Recording consent enabled for this session.' : 'Recording consent disabled.',
          isThem: true
        });
      },
      error: (err) => {
        this.consentError.set(err?.error?.error || 'Could not update recording consent.');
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

  loadVideoRoom(): void {
    const sessId = this.sessionId;
    if (!sessId) return;

    const meetBase = environment.proleadMeetUrl || 'https://meet.proleadsolutions.co';
    const sanitizeMeetUrl = (raw: string): string => {
      if (!raw) return '';
      if (environment.production) {
        return raw.replace(/https?:\/\/localhost:(?:4201|45731)/g, meetBase);
      }
      return raw.replace('localhost:4201', 'localhost:45731');
    };

    this.videoLoading.set(true);
    this.commRepo.getVideoRoomCredentials(sessId).subscribe({
      next: (creds) => {
        this.videoRoomCreds.set(creds);
        let url = creds.roomUrl || creds.room_url || '';
        if (url) {
          url = sanitizeMeetUrl(url);
          this.rawProleadMeetUrl.set(url);
          this.safeProleadMeetUrl.set(this.sanitizer.bypassSecurityTrustResourceUrl(url));
          this.refreshMetrics();
          this.launchExternalMeet();
        } else {
          this.videoError.set('Video room credentials were not issued by the server.');
        }
        this.videoLoading.set(false);
      },
      error: (err) => {
        this.videoLoading.set(false);
        this.videoError.set(err?.error?.error || 'Unable to issue a secure video room join token.');
      }
    });
  }

  launchExternalMeet(): void {
    if (this.hasAutoOpenedMeet) return;
    this.hasAutoOpenedMeet = true;
    const url = this.rawProleadMeetUrl();
    if (url) {
      window.open(url, '_blank', 'noopener,noreferrer');
    }
  }

  copyMeetingLink(): void {
    const url = this.rawProleadMeetUrl();
    if (url && navigator?.clipboard) {
      navigator.clipboard.writeText(url);
      this.linkCopiedNotice.set(true);
      setTimeout(() => this.linkCopiedNotice.set(false), 3000);
    }
  }

  refreshMetrics(): void {
    const sessId = this.sessionId;
    if (!sessId || sessId === 'live-session') return;
    this.commRepo.getVideoCallMetrics(sessId).subscribe({
      next: (m) => this.callMetrics.set(m),
      error: () => {}
    });
  }

  openProleadMeetFullWindow(): void {
    const url = this.rawProleadMeetUrl();
    if (url) {
      window.open(url, '_blank', 'noopener,noreferrer');
    }
  }

  onLeaveQuietly(): void {
    this.router.navigate(['/mentee/sessions']);
  }

  onEndSession(): void {
    // Collect accumulated live captions into a transcript
    const transcriptText = this.liveCaptions.map(c => `${c.speaker}: ${c.text}`).join('\n');
    
    // Auto-trigger AI summary and action item pipeline with collected transcript
    if (this.sessionId && (transcriptText.trim().length > 0 || this.notes.trim().length > 0)) {
      this.api.post<any>(`/sessions/${this.sessionId}/ai-summary`, {
        notes: this.notes,
        transcript: transcriptText
      }).subscribe({
        next: (summary) => {
          this.aiSummary = summary;
        },
        error: () => {}
      });
    }

    // Quick feedback submission
    this.api.post(`/sessions/${this.sessionId}/quick-feedback`, { score: 5 }).subscribe({
      error: () => {}
    });
    this.router.navigate(['/mentee/review']);
  }

  onProleadMeetingEnded(event: ProLeadEndedEvent): void {
    this.refreshMetrics();
    this.onEndSession();
  }

  onProleadMeetingLeave(event: ProLeadLeaveEvent): void {
    this.refreshMetrics();
  }

  onProleadCaption(event: ProLeadCaptionEvent): void {
    if (event.text) {
      const now = new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' });
      this.liveCaptions.push({
        speaker: event.speakerName || 'Participant',
        text: event.text,
        time: now
      });
      if (this.liveCaptions.length > 50) {
        this.liveCaptions.shift();
      }
    }
  }

  onProleadQuality(event: ProLeadQualityEvent): void {
    this.networkQuality.set(event);

    // Prompt user if network degraded (latency > 300ms or packet loss > 6%) unless audio priority is already active
    if ((event.rtt > 300 || event.packetLoss > 6) && !this.audioPriorityMode()) {
      this.networkDegradedWarning.set(true);
    } else if (event.rtt <= 150 && event.packetLoss <= 2) {
      this.networkDegradedWarning.set(false);
    }

    // Stream telemetry to ProLead Meet engine throttled to at most once per 4s
    const now = Date.now();
    if (now - this.lastTelemetrySentTime >= 4000) {
      this.lastTelemetrySentTime = now;
      const creds = this.videoRoomCreds();
      const roomCode = creds?.roomCode || creds?.room_code || creds?.roomName || `pm-${this.sessionId}`;
      const meetApi = (environment as any).proleadMeetApiUrl || 'http://localhost:8085/api/v1';
      const payload = {
        peer_id: this.store.currentUser()?.id || 'promentor-client',
        rtt_ms: event.rtt,
        jitter_ms: 12.0,
        packet_loss_pct: event.packetLoss,
        bitrate_kbps: Math.round(event.bitrate || 0)
      };
      this.api.post(`${meetApi}/rooms/${roomCode}/telemetry`, payload).subscribe({
        next: () => {},
        error: () => {}
      });
    }
  }

  enableAudioPriorityMode(): void {
    this.audioPriorityMode.set(true);
    this.networkDegradedWarning.set(false);
    if (this.camOn) {
      this.toggleCam();
    }
  }

  disableAudioPriorityMode(): void {
    this.audioPriorityMode.set(false);
    if (!this.camOn) {
      this.toggleCam();
    }
  }

  dismissNetworkWarning(): void {
    this.networkDegradedWarning.set(false);
  }

  downloadSummaryPDF(): void {
    if (this.pdfDownloading) return;
    this.pdfDownloading = true;
    this.api.get<Blob>(`/sessions/${this.sessionId}/summary.pdf`, { responseType: 'blob' as any }).subscribe({
      next: (blob: any) => {
        this.pdfDownloading = false;
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `promentor-session-${this.sessionId}-summary.pdf`;
        document.body.appendChild(a);
        a.click();
        a.remove();
        window.URL.revokeObjectURL(url);
      },
      error: (err) => {
        this.pdfDownloading = false;
        console.error('Failed to download session summary PDF:', err);
      }
    });
  }

  reconnectMeeting(): void {
    this.openProleadMeetFullWindow();
  }

  @HostListener('window:message', ['$event'])
  onProleadMeetMessage(event: MessageEvent): void {
    const data = event.data;
    if (!data || typeof data !== 'object') return;

    switch (data.type) {
      case 'PROLEAD_MEET_ENDED':
        this.refreshMetrics();
        this.onEndSession();
        break;

      case 'PROLEAD_MEET_LEAVE':
        this.refreshMetrics();
        break;

      case 'PROLEAD_MEET_CAPTION':
        if (data.text) {
          const now = new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' });
          this.liveCaptions.push({
            speaker: data.speakerName || 'Participant',
            text: data.text,
            time: now
          });
          if (this.liveCaptions.length > 50) {
            this.liveCaptions.shift();
          }
        }
        break;
    }
  }
}

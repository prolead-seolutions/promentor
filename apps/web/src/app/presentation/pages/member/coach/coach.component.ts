import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { forkJoin } from 'rxjs';
import { AppStore } from '@presentation/state/app.store';
import { UserRepository } from '@core/domain/repositories/user.repository';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { GoalTaskRepository } from '@core/domain/repositories/goal-task.repository';
import { ApiClient } from '@core/infrastructure/api/api-client.service';
import { MentorshipSession } from '@core/domain/models/session.model';
import { GoalTask } from '@core/domain/models/goal-task.model';

export type CoachingTrack = 'roleplay' | 'rfc' | 'negotiation' | 'skiplevel';

export interface CoachingTrackInfo {
  id: CoachingTrack;
  name: string;
  icon: string;
  badge: string;
  description: string;
  quickPrompts: string[];
}

export interface ChatMessage {
  id: string;
  sender: 'coach' | 'user';
  text: string;
  time?: string;
  track?: CoachingTrack;
}

@Component({
  selector: 'app-coach',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './coach.component.html',
  styleUrl: './coach.component.scss'
})
export class CoachComponent implements OnInit {
  private readonly store = inject(AppStore);
  private readonly userRepo = inject(UserRepository);
  private readonly sessionRepo = inject(SessionRepository);
  private readonly goalTaskRepo = inject(GoalTaskRepository);
  private readonly api = inject(ApiClient);

  readonly user = this.store.currentUser;
  readonly sessions = signal<MentorshipSession[]>([]);
  readonly tasks = signal<GoalTask[]>([]);
  readonly isTyping = signal<boolean>(false);
  readonly copiedMessageId = signal<string | null>(null);
  readonly savedTaskId = signal<string | null>(null);
  readonly bookmarkedMsgId = signal<string | null>(null);

  readonly tracks: CoachingTrackInfo[] = [
    {
      id: 'roleplay',
      name: 'Pushback Simulator',
      icon: 'roleplay',
      badge: 'Executive Review',
      description: 'Rehearse high-stakes executive pushback and pressure-test your promotion answers.',
      quickPrompts: [
        'Help me rehearse the "why now?" answer for Director promotion',
        'What if leadership says "Wait until next cycle"?',
        'Challenge my operational scope as an IC-to-Director'
      ]
    },
    {
      id: 'rfc',
      name: 'Strategy & RFC Review',
      icon: 'rfc',
      badge: 'Systems & Architecture',
      description: 'Audit architectural proposals, failure domains, blast radiuses, and business ROI.',
      quickPrompts: [
        'Pressure-test Distributed Cache Invalidation RFC',
        'How to frame Redis failover impact to non-technical leadership',
        'Evaluate blast radius of our Q1 platform migration'
      ]
    },
    {
      id: 'negotiation',
      name: 'Band & Compensation',
      icon: 'negotiation',
      badge: 'Career Calibration',
      description: 'Calibrate director scope, level expectations, equity grants, and band negotiation.',
      quickPrompts: [
        'How to anchor on scope before compensation',
        'Responding to "You are at the top of the Staff band"',
        'Structuring 12-month deliverables for equity refresh'
      ]
    },
    {
      id: 'skiplevel',
      name: 'Skip-Level 1:1 Prep',
      icon: 'skiplevel',
      badge: 'Strategic Alignment',
      description: 'Prepare strategic horizon-scanning questions and informal executive coalition building.',
      quickPrompts: [
        'High-leverage questions for VP Engineering 1:1',
        'Framing organizational risk without sounding defensive',
        'Summarise what changed across my roadmap since my last session'
      ]
    }
  ];

  readonly activeTrack = signal<CoachingTrack>('roleplay');

  readonly currentTrackInfo = computed(() => {
    const id = this.activeTrack();
    return this.tracks.find(t => t.id === id) || this.tracks[0];
  });

  inputText = '';

  readonly firstName = computed(() => {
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
    return 'Leader';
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

  readonly nextSessionInfo = computed(() => {
    const ns = this.nextSession();
    if (!ns) return null;
    const mName = ns.mentorName ? ns.mentorName.split(' ')[0] : 'Mentor';
    const dStr = ns.date || 'Upcoming';
    const tStr = ns.time || '';
    return `${mName} · ${dStr} ${tStr}`.trim();
  });

  readonly milestoneProgress = computed(() => {
    const list = this.tasks();
    if (!list.length) return 0;
    const done = list.filter(t => t.status === 'done').length;
    return Math.round((done / list.length) * 100);
  });

  readonly activeMilestonesCount = computed(() => {
    return this.tasks().filter(t => t.status !== 'done').length;
  });

  readonly milestoneTitle = computed(() => {
    const list = this.tasks();
    const active = list.find(t => t.status === 'in_progress') || list.find(t => t.status === 'todo');
    return active?.title || (list.length > 0 ? list[0].title : '');
  });

  readonly messages = signal<ChatMessage[]>([]);

  ngOnInit(): void {
    forkJoin({
      sessions: this.sessionRepo.getSessions(),
      tasks: this.goalTaskRepo.listTasks(),
      profile: this.userRepo.getProfile()
    }).subscribe({
      next: (res) => {
        if (res.sessions) this.sessions.set(res.sessions);
        if (res.tasks) this.tasks.set(res.tasks);
        this.initCoachGreeting();
      },
      error: () => {
        this.initCoachGreeting();
      }
    });
  }

  selectTrack(track: CoachingTrack): void {
    if (this.activeTrack() === track) return;
    this.activeTrack.set(track);
    const trackInfo = this.tracks.find(t => t.id === track);
    if (!trackInfo) return;

    const handoverText = `Switched to ${trackInfo.name} (${trackInfo.badge}). ${trackInfo.description} What specific scenario would you like to explore?`;
    this.messages.update(list => [
      ...list,
      {
        id: 'track_' + Date.now(),
        sender: 'coach',
        text: handoverText,
        time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }),
        track
      }
    ]);
    this.scrollLogToBottom();
  }

  private initCoachGreeting(): void {
    try {
      const saved = localStorage.getItem('pm_coach_messages');
      if (saved) {
        const parsed = JSON.parse(saved);
        if (Array.isArray(parsed) && parsed.length > 0) {
          this.messages.set(parsed);
          return;
        }
      }
    } catch {}

    const count = this.activeMilestonesCount();
    const currentTask = this.milestoneTitle();
    const mentor = this.mentorName();

    let text: string;
    if (this.tasks().length === 0) {
      text = `Good day, ${this.firstName()}. I am your AI career coach. You have not added any roadmap milestones or scheduled mentor sessions yet. How can I help you get started or structure your career goals today?`;
    } else {
      text = `Good day, ${this.firstName()}. Looking at your roadmap, you have ${count} active milestone${count === 1 ? '' : 's'}${currentTask ? ` (currently focusing on "${currentTask}")` : ''}.${mentor ? ` Your upcoming session is with ${mentor}.` : ''} What career decision or executive conversation would you like to pressure-test today?`;
    }

    const initial: ChatMessage[] = [
      {
        id: 'c1',
        sender: 'coach',
        text,
        time: 'Just now',
        track: 'roleplay'
      }
    ];
    this.messages.set(initial);
    try {
      localStorage.setItem('pm_coach_messages', JSON.stringify(initial));
    } catch {}
  }

  resetConversation(): void {
    try {
      localStorage.removeItem('pm_coach_messages');
    } catch {}
    this.messages.set([]);
    this.initCoachGreeting();
  }

  sendSuggestion(suggestion: string): void {
    this.postMessage(suggestion);
  }

  onKeydown(event: KeyboardEvent): void {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      this.onSend();
    }
  }

  onSend(): void {
    const text = this.inputText.trim();
    if (!text || this.isTyping()) return;
    this.inputText = '';
    this.postMessage(text);
  }

  private postMessage(userText: string): void {
    const nowStr = new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
    const currentTrack = this.activeTrack();

    this.messages.update(list => {
      const updated = [
        ...list,
        { id: 'usr_' + Date.now(), sender: 'user' as const, text: userText, time: nowStr, track: currentTrack }
      ];
      try {
        localStorage.setItem('pm_coach_messages', JSON.stringify(updated));
      } catch {}
      return updated;
    });

    this.isTyping.set(true);
    this.scrollLogToBottom();

    this.api.post<{ reply: string; track: string; key_moments?: string[]; action_items?: string[] }>('/sessions/ai-copilot/chat', {
      message: userText,
      track: currentTrack
    }).subscribe({
      next: (resp) => {
        this.isTyping.set(false);
        const replyText = resp?.reply || this.generateCoachReply(userText, currentTrack);
        this.messages.update(list => {
          const updated = [
            ...list,
            {
              id: 'c_' + Date.now(),
              sender: 'coach' as const,
              text: replyText,
              time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }),
              track: currentTrack
            }
          ];
          try {
            localStorage.setItem('pm_coach_messages', JSON.stringify(updated));
          } catch {}
          return updated;
        });
        this.scrollLogToBottom();
      },
      error: () => {
        // Fallback to offline grounded synthesis if network is temporarily disconnected
        const reply = this.generateCoachReply(userText, currentTrack);
        this.isTyping.set(false);
        this.messages.update(list => {
          const updated = [
            ...list,
            {
              id: 'c_' + Date.now(),
              sender: 'coach' as const,
              text: reply,
              time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }),
              track: currentTrack
            }
          ];
          try {
            localStorage.setItem('pm_coach_messages', JSON.stringify(updated));
          } catch {}
          return updated;
        });
        this.scrollLogToBottom();
      }
    });
  }

  copyMessage(msg: ChatMessage): void {
    navigator.clipboard.writeText(msg.text).then(() => {
      this.copiedMessageId.set(msg.id);
      setTimeout(() => this.copiedMessageId.set(null), 2000);
    });
  }

  addToActionTasks(msg: ChatMessage): void {
    const title = this.deriveTaskTitle(msg.text);
    this.goalTaskRepo.createTask({
      title,
      description: `Action item synthesized by AI Coach: "${msg.text.slice(0, 180)}..."`,
      priority: 'high'
    }).subscribe({
      next: (created) => {
        this.savedTaskId.set(msg.id);
        this.tasks.update(list => [...list, created]);
        setTimeout(() => this.savedTaskId.set(null), 2500);
      }
    });
  }

  bookmarkForSession(msg: ChatMessage): void {
    this.bookmarkedMsgId.set(msg.id);
    setTimeout(() => this.bookmarkedMsgId.set(null), 2500);
  }

  reframeMessage(msg: ChatMessage, tone: 'concise' | 'executive' | 'candid'): void {
    let prompt = '';
    if (tone === 'concise') {
      prompt = `Make this framing punchier and under 30 words: "${msg.text.slice(0, 120)}..."`;
    } else if (tone === 'executive') {
      prompt = `Re-frame this with C-level business impact & risk metrics: "${msg.text.slice(0, 120)}..."`;
    } else {
      prompt = `Give me the brutally candid, unfiltered pressure-test for this: "${msg.text.slice(0, 120)}..."`;
    }
    this.postMessage(prompt);
  }

  private deriveTaskTitle(text: string): string {
    const t = text.toLowerCase();
    if (t.includes('rfc') || t.includes('cache')) {
      return 'Draft Architecture RFC failure domains & p99 latency SLA';
    }
    if (t.includes('why now') || t.includes('director')) {
      return 'Prepare 30-second "Why Now" Director promotion case';
    }
    if (t.includes('skip-level')) {
      return 'Formulate 3 strategic horizon-scanning questions for VP 1:1';
    }
    if (t.includes('scope') || t.includes('band') || t.includes('compensation')) {
      return 'Calibrate 12-month engineering leadership scope charter';
    }
    return 'Execute executive coaching action item with mentor';
  }

  private generateCoachReply(query: string, track: CoachingTrack): string {
    const q = query.toLowerCase();

    if (track === 'rfc' || q.includes('rfc') || q.includes('cache') || q.includes('architecture')) {
      return 'For your Architecture RFC on Distributed Cache Invalidation: Frame the proposal around business failure risk rather than Redis commands. Point 1: Quantify p99 latency spikes during cache stampedes and their revenue cost. Point 2: Define strict circuit breakers with local in-memory fallbacks. Point 3: Propose a canary shadow-traffic test before touching production clusters.';
    }

    if (track === 'negotiation' || q.includes('band') || q.includes('compensation') || q.includes('negotiat')) {
      return 'Anchor on scope before compensation: "I want to ensure we agree on the 12-month platform deliverables for this role first. Once we lock the organizational charter, aligning the band is straightforward." If they claim you are at the top of the Staff band, use that as explicit justification for the Director title transition.';
    }

    if (track === 'skiplevel' || q.includes('skip-level') || q.includes('vp') || q.includes('1:1')) {
      return 'For your skip-level 1:1: Don\'t treat it as a status report. Treat it as strategic horizon scanning. Ask: "What is the biggest operational risk keeping you up about our engineering org over the next 12 months, and how can my team de-risk it?" This immediately signals Director-level organizational awareness.';
    }

    if (q.includes('why now') || q.includes('timing')) {
      return 'Try this framing: "The organization is reorganizing its core infrastructure now — waiting an extra cycle risks an external hire inheriting this scope. I’ve owned cross-system reliability and team alignment for two quarters; the Director title eliminates the authority mismatch." Practice delivering that in under 30 seconds.';
    }

    if (q.includes('no') || q.includes('not this cycle') || q.includes('pushback')) {
      return `When leadership says "not this cycle", never accept it passively. Ask: "What specific operational outcome or leadership proof-point is needed to make this an unequivocal yes next cycle? Let's write that down today." Then bring those exact criteria to ${this.mentorName()} in your upcoming session to build your evidence dossier.`;
    }

    if (q.includes('changed') || q.includes('summar') || q.includes('status')) {
      return `Summary of your progress: Roadmap is at ${this.milestoneProgress()}% completion. You have completed the Competency Mapping milestone and have "${this.milestoneTitle()}" in flight. Your next session is ${this.nextSessionInfo()}.`;
    }

    return `Lead directly with the friction point: "Here is the exact dilemma I'm facing: [describe 1 sentence]. Here is my proposal. What blind spots am I overlooking?" Notice where you feel resistance — that is where the growth leverage sits.`;
  }

  private scrollLogToBottom(): void {
    setTimeout(() => {
      const el = document.getElementById('coachLog');
      if (el) {
        el.scrollTop = el.scrollHeight;
      }
    }, 50);
  }
}

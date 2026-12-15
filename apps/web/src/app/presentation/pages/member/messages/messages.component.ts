import { Component, OnInit, OnDestroy, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { CommunicationRepository } from '@core/domain/repositories/communication.repository';
import { AppStore } from '@presentation/state/app.store';
import { TokenSessionService } from '@core/infrastructure/auth/token-session.service';
import { environment } from '@env/environment';

interface ThreadItem {
  id: string;
  name: string;
  role: string;
  avatarClass: string;
  lastMessage: string;
  time: string;
  peerId: string;
}

interface MessageEntry {
  id: string;
  sender: 'them' | 'me';
  senderName: string;
  text: string;
  isFile?: boolean;
}

@Component({
  selector: 'app-messages',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './messages.component.html',
  styleUrl: './messages.component.scss'
})
export class MessagesComponent implements OnInit, OnDestroy {
  private readonly sessionRepo = inject(SessionRepository);
  private readonly commsRepo = inject(CommunicationRepository);
  readonly store = inject(AppStore);
  private readonly tokenSession = inject(TokenSessionService);

  readonly selectedThreadId = signal<string>('');
  replyText = '';
  readonly threads = signal<ThreadItem[]>([]);
  readonly threadMessages = signal<Record<string, MessageEntry[]>>({});
  private socket: WebSocket | null = null;

  readonly activeThread = computed(() => {
    const tid = this.selectedThreadId();
    return this.threads().find(t => t.id === tid) || this.threads()[0] || null;
  });

  readonly activeMessages = computed(() => {
    const tid = this.selectedThreadId();
    return this.threadMessages()[tid] || [];
  });

  ngOnInit(): void {
    this.sessionRepo.getSessions().subscribe({
      next: (sessions) => {
        if (sessions && sessions.length > 0) {
          const uniqueThreads: ThreadItem[] = [];
          const seen = new Set<string>();

          for (const s of sessions) {
            const peerId = this.store.currentRole() === 'mentor' ? s.menteeId : s.mentorId;
            const peerName = this.store.currentRole() === 'mentor' ? s.menteeName : s.mentorName;
            const peerTitle = this.store.currentRole() === 'mentor' ? 'Mentee' : (s.mentorTitle || 'Lead Mentor');

            if (peerId && !seen.has(peerId)) {
              seen.add(peerId);
              uniqueThreads.push({
                id: peerId,
                name: peerName || 'Mentorship Partner',
                role: peerTitle,
                avatarClass: 'phM',
                lastMessage: s.topic ? `Topic: ${s.topic}` : 'Upcoming Mentorship Session',
                time: s.date || 'Upcoming',
                peerId
              });
            }
          }

          if (uniqueThreads.length > 0) {
            this.threads.set(uniqueThreads);
            this.selectThread(uniqueThreads[0].id);
          }
        }
      }
    });

    this.initWebSocket();
  }

  ngOnDestroy(): void {
    if (this.socket) {
      this.socket.close();
      this.socket = null;
    }
  }

  private initWebSocket(): void {
    try {
      const token = this.tokenSession.accessToken() || '';
      const wsUrl = `${environment.wsUrl}/messages/ws?token=${encodeURIComponent(token)}`;

      this.socket = new WebSocket(wsUrl);

      this.socket.onmessage = (event: MessageEvent) => {
        try {
          const data = JSON.parse(event.data);
          if (data && data.sender_id && data.content) {
            const senderId = data.sender_id;
            const currentUserId = this.store.currentUser()?.id;
            if (senderId !== currentUserId) {
              const incoming: MessageEntry = {
                id: data.id || ('msg_' + Date.now()),
                sender: 'them',
                senderName: this.threads().find(t => t.id === senderId)?.name || 'Mentorship Partner',
                text: data.content,
                isFile: !!data.attachment_url
              };

              this.threadMessages.update(map => ({
                ...map,
                [senderId]: [...(map[senderId] || []), incoming]
              }));

              this.threads.update(list => list.map(t => {
                if (t.id === senderId) {
                  return { ...t, lastMessage: data.content, time: 'Just now' };
                }
                return t;
              }));

              setTimeout(() => {
                const el = document.getElementById('msgLog');
                if (el) el.scrollTop = el.scrollHeight;
              }, 50);
            }
          }
        } catch {
          // ignore non-json messages
        }
      };

      this.socket.onerror = () => {
        // Fallback to polling or standard HTTP
      };
    } catch {
      // WebSocket initialization failure fallback
    }
  }

  selectThread(id: string): void {
    this.selectedThreadId.set(id);
    const thread = this.threads().find(t => t.id === id);
    if (thread?.peerId) {
      this.commsRepo.getHistory(thread.peerId).subscribe({
        next: (msgs) => {
          if (msgs && msgs.length > 0) {
            const currentUserId = this.store.currentUser()?.id || '';
            const mapped: MessageEntry[] = msgs.map(m => ({
              id: m.id,
              sender: m.senderId === currentUserId ? 'me' : 'them',
              senderName: m.senderId === currentUserId ? 'You' : thread.name,
              text: m.content,
              isFile: !!m.attachmentUrl
            }));
            this.threadMessages.update(map => ({
              ...map,
              [id]: mapped
            }));
          }
        }
      });
    }
  }

  sendMsg(): void {
    const text = this.replyText.trim();
    if (!text) return;
    this.replyText = '';

    const tid = this.selectedThreadId();
    const newMsg: MessageEntry = {
      id: 'msg_' + Date.now(),
      sender: 'me',
      senderName: 'You',
      text
    };

    this.threadMessages.update(map => ({
      ...map,
      [tid]: [...(map[tid] || []), newMsg]
    }));

    const peer = this.activeThread();
    if (peer?.peerId) {
      this.commsRepo.sendMessage(peer.peerId, text).subscribe({
        error: () => {}
      });
    }

    setTimeout(() => {
      const el = document.getElementById('msgLog');
      if (el) el.scrollTop = el.scrollHeight;
    }, 50);
  }

  onFileSelected(event: Event): void {
    const input = event.target as HTMLInputElement;
    if (!input.files || input.files.length === 0) return;
    const file = input.files[0];
    const tid = this.selectedThreadId();
    if (!tid) return;

    const newMsg: MessageEntry = {
      id: 'msg_file_' + Date.now(),
      sender: 'me',
      senderName: 'You',
      text: file.name,
      isFile: true
    };

    this.threadMessages.update(map => ({
      ...map,
      [tid]: [...(map[tid] || []), newMsg]
    }));

    const peer = this.activeThread();
    if (peer?.peerId) {
      this.commsRepo.sendMessage(peer.peerId, `[Shared Document: ${file.name}]`).subscribe();
    }

    input.value = '';
    setTimeout(() => {
      const el = document.getElementById('msgLog');
      if (el) el.scrollTop = el.scrollHeight;
    }, 50);
  }
}

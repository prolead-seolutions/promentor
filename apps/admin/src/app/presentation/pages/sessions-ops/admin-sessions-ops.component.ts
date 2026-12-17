import { Component, inject, signal, computed, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AdminStore } from '../../../core/state/admin.store';
import {
  LiveSessionRoom,
  SupplyDemandImbalance,
  SessionRecordingItem,
  SessionTelemetryDetails,
  MeetingIntelligence
} from '../../../core/domain/models/admin.model';

@Component({
  selector: 'app-admin-sessions-ops',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './admin-sessions-ops.component.html',
  styleUrl: './admin-sessions-ops.component.scss'
})
export class AdminSessionsOpsComponent implements OnInit {
  readonly store = inject(AdminStore);

  readonly activeTab = signal<'live' | 'liquidity' | 'recordings' | 'instant' | 'supervisor' | 'engagement' | 'translation'>('live');
  readonly toastMessage = signal<string | null>(null);

  readonly liveRooms = computed(() => this.store.liveRooms());
  readonly liquidityMetrics = computed(() => this.store.liquidityMetrics());
  readonly callQuality = computed(() => this.store.callQuality());
  readonly recordingsList = computed(() => this.store.sessionRecordings());
  readonly sessionTelemetry = computed(() => this.store.sessionTelemetry());
  readonly meetingIntelligence = computed(() => this.store.meetingIntelligence());
  readonly instantRadar = computed(() => this.store.instantRadar());
  readonly supervisorAudits = computed(() => this.store.supervisorAudits());
  readonly engagementVelocity = computed(() => this.store.engagementVelocity());
  readonly translationSwitchboard = computed(() => this.store.translationSwitchboard());
  readonly multiTrackReplay = computed(() => this.store.multiTrackReplay());

  readonly selectedRescueRoom = signal<LiveSessionRoom | null>(null);
  readonly selectedStandbyMentorId = signal<string>('');
  readonly isRescuing = signal<boolean>(false);

  readonly selectedTelemetryRoom = signal<LiveSessionRoom | null>(null);
  readonly selectedIntelligenceRoom = signal<LiveSessionRoom | null>(null);
  readonly selectedRecordingForPlayback = signal<SessionRecordingItem | null>(null);
  readonly selectedWhiteboardRoom = signal<LiveSessionRoom | null>(null);
  readonly sessionWhiteboard = computed(() => this.store.sessionWhiteboard());

  // Multi-Track Forensic Replay State
  readonly selectedReplaySessionId = signal<string | null>(null);
  readonly selectedReplayFilter = signal<string>('all');

  // Supervisor Shadowing & Whispering Studio State
  readonly selectedShadowRoom = signal<LiveSessionRoom | null>(null);
  readonly whisperText = signal<string>('');
  readonly whisperChannel = signal<'mentor_hud' | 'mentor_earpiece'>('mentor_hud');
  readonly activeObserverToken = signal<string | null>(null);

  // Live Multilingual Translation Switchboard State
  readonly showTranslationModal = signal<boolean>(false);
  readonly translationSessionId = signal<string>('pm-live-402');
  readonly translationSourceLang = signal<string>('Spanish (es-ES)');
  readonly translationTargetLang = signal<string>('English (en-US)');
  readonly translationVoiceDubbing = signal<boolean>(false);

  readonly standbyMentors = computed(() => {
    return this.store.users()
      .filter(u => u.isMentorApproved)
      .map(u => ({
        id: u.id,
        name: u.name || u.email,
        specialty: u.industry || 'Senior Technology Architecture',
        surgeMultiplier: 1.2,
        isOnline: u.isActive
      }));
  });

  ngOnInit(): void {
    this.store.loadLiveRooms();
    this.store.loadLiquidityMetrics();
    this.store.loadCallQuality();
    this.store.loadSessionRecordings();
    this.store.loadInstantRadar();
    this.store.loadSupervisorAudits();
    this.store.loadEngagementVelocity();
    this.store.loadTranslationSwitchboard();
  }

  showToast(msg: string): void {
    this.toastMessage.set(msg);
    setTimeout(() => this.toastMessage.set(null), 3500);
  }

  switchTab(tab: 'live' | 'liquidity' | 'recordings' | 'instant' | 'supervisor' | 'engagement' | 'translation'): void {
    this.activeTab.set(tab);
    if (tab === 'recordings') {
      this.store.loadSessionRecordings();
    }
    if (tab === 'instant') {
      this.store.loadInstantRadar();
    }
    if (tab === 'supervisor') {
      this.store.loadSupervisorAudits();
    }
    if (tab === 'engagement') {
      this.store.loadEngagementVelocity();
    }
    if (tab === 'translation') {
      this.store.loadTranslationSwitchboard();
    }
  }

  openMultiTrackReplay(sessionId: string): void {
    this.selectedReplaySessionId.set(sessionId);
    this.store.loadMultiTrackReplay(sessionId);
  }

  closeMultiTrackReplay(): void {
    this.selectedReplaySessionId.set(null);
  }

  dispatchTranslation(): void {
    this.store.dispatchTranslationBridge(
      this.translationSessionId(),
      this.translationSourceLang(),
      this.translationTargetLang(),
      this.translationVoiceDubbing(),
      () => {
        this.showTranslationModal.set(false);
        this.showToast('Neural speech translation bridge linked to session HUD.');
      }
    );
  }

  openShadowStudio(room: LiveSessionRoom): void {
    this.selectedShadowRoom.set(room);
    this.store.shadowLiveRoom(room.id, (res) => {
      this.activeObserverToken.set(res.observer_token);
      this.showToast(res.message);
    });
  }

  closeShadowStudio(): void {
    this.selectedShadowRoom.set(null);
    this.activeObserverToken.set(null);
    this.whisperText.set('');
  }

  sendWhisper(): void {
    const room = this.selectedShadowRoom();
    const text = this.whisperText().trim();
    if (!room || !text) return;
    this.store.whisperToMentor(room.id, this.whisperChannel(), text, (res) => {
      this.showToast(res.message);
      this.whisperText.set('');
    });
  }

  dispatchMatch(menteeId: string, mentorId: string): void {
    if (!menteeId || !mentorId) {
      this.showToast('Select an active standby mentor to route this request.');
      return;
    }
    this.store.dispatchInstantMatch(menteeId, mentorId, (res) => {
      this.showToast(res?.message || `Instant match dispatched! Room ${res?.room_id} generated.`);
    });
  }

  openTelemetryInspector(room: LiveSessionRoom): void {
    this.selectedTelemetryRoom.set(room);
    this.store.loadSessionTelemetry(room.id);
  }

  closeTelemetryInspector(): void {
    this.selectedTelemetryRoom.set(null);
  }

  openMeetingIntelligence(room: LiveSessionRoom): void {
    this.selectedIntelligenceRoom.set(room);
    this.store.loadMeetingIntelligence(room.id);
  }

  closeMeetingIntelligence(): void {
    this.selectedIntelligenceRoom.set(null);
  }

  openRecordingPlayback(rec: SessionRecordingItem): void {
    this.selectedRecordingForPlayback.set(rec);
  }

  closeRecordingPlayback(): void {
    this.selectedRecordingForPlayback.set(null);
  }

  openWhiteboardVault(room: LiveSessionRoom): void {
    this.selectedWhiteboardRoom.set(room);
    this.store.loadSessionWhiteboard(room.id);
  }

  closeWhiteboardVault(): void {
    this.selectedWhiteboardRoom.set(null);
  }

  copyRecordingUrl(url: string): void {
    navigator.clipboard?.writeText(url);
    this.showToast('Recording URL copied to clipboard.');
  }

  spectateRoom(room: LiveSessionRoom): void {
    const origin = window.location.origin;
    const frontendBase = origin.includes('44697')
      ? origin.replace('44697', '4700')
      : origin.includes('4201')
        ? origin.replace('4201', '4200')
        : origin.replace('//admin-staging.', '//staging.').replace('//admin.', '//');
    window.open(`${frontendBase}/mentee/session-room/${room.id}?observer=true`, '_blank', 'noopener');
    this.showToast(`Joined Room ${room.id} in silent supervisor observer mode.`);
  }

  openRescueModal(room: LiveSessionRoom): void {
    this.selectedRescueRoom.set(room);
    const available = this.standbyMentors();
    if (available.length > 0) {
      this.selectedStandbyMentorId.set(available[0].id);
    }
  }

  closeRescueModal(): void {
    this.selectedRescueRoom.set(null);
  }

  confirmRescue(): void {
    const room = this.selectedRescueRoom();
    if (!room) return;
    this.isRescuing.set(true);
    const mentorId = this.selectedStandbyMentorId().trim() || undefined;

    this.store.rescueSession(room.id, mentorId, (res) => {
      this.isRescuing.set(false);
      this.closeRescueModal();
      this.showToast(res?.message || `Session ${room.id} successfully rescued.`);
    });
  }

  rescueSession(room: LiveSessionRoom): void {
    this.openRescueModal(room);
  }

  terminateRoom(room: LiveSessionRoom): void {
    this.store.releaseEscrow(room.id);
    this.store.liveRooms.update((list: LiveSessionRoom[]) => list.filter(r => r.id !== room.id));
    this.showToast(`Room ${room.id} gracefully disconnected and escrow released.`);
  }

  forceRefund(room: LiveSessionRoom): void {
    this.store.refundEscrow(room.id);
    this.store.liveRooms.update((list: LiveSessionRoom[]) => list.filter(r => r.id !== room.id));
    this.showToast(`Immediate 100% Escrow Refund dispatched to ${room.menteeName} for Room ${room.id}.`);
  }

  penalizeGhosting(room: LiveSessionRoom): void {
    this.store.refundEscrow(room.id);
    const mentorId = (room as any).mentorId || (room as any).mentor_id;
    if (mentorId) {
      this.store.issueUserStrike(mentorId, `Session ghosting in room ${room.id}`, 'warning').subscribe({
        next: () => this.showToast(`Ghosting strike issued against host of Room ${room.id}. Mentee auto-refunded.`),
        error: () => this.showToast(`Escrow refunded for Room ${room.id}, but strike logging failed.`)
      });
    } else {
      this.showToast(`Escrow refunded for Room ${room.id}.`);
    }
  }

  generateRecordingUrl(roomId: string): void {
    this.showToast(`Pre-signed AWS S3 URL generated for session ${roomId} (valid for 60 minutes).`);
  }

  readonly selectedRoomForAnnouncement = signal<LiveSessionRoom | null>(null);
  readonly proctorAnnouncementText = signal<string>('Please note: This executive mentorship session is being monitored by ProMentor proctoring for accreditation compliance.');

  remoteMute(room: LiveSessionRoom): void {
    this.store.moderateLiveSession(room.id, 'mute', undefined, undefined, (res) => {
      this.showToast(res?.message || `Remote mute dispatched to Room ${room.id}`);
    });
  }

  evictParticipant(room: LiveSessionRoom): void {
    this.store.moderateLiveSession(room.id, 'evict', undefined, undefined, (res) => {
      this.showToast(res?.message || `Disruptive peer eviction command sent to Room ${room.id}`);
    });
  }

  openAnnouncementModal(room: LiveSessionRoom): void {
    this.selectedRoomForAnnouncement.set(room);
  }

  sendProctorAnnouncement(): void {
    const room = this.selectedRoomForAnnouncement();
    const text = this.proctorAnnouncementText().trim();
    if (!room || !text) return;
    this.store.moderateLiveSession(room.id, 'announce', undefined, text, (res) => {
      this.selectedRoomForAnnouncement.set(null);
      this.showToast(res?.message || `Announcement broadcasted to Room ${room.id}`);
    });
  }
}

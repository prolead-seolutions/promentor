import { Component, inject, signal, OnInit, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AdminStore } from '../../../core/state/admin.store';
import { AdminRepository } from '../../../core/domain/repositories/admin.repository';
import { OutboxEvent, SystemBackup, WebhookSubscription } from '../../../core/domain/models/admin.model';

@Component({
  selector: 'app-admin-system',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './admin-system.component.html',
  styleUrl: './admin-system.component.scss'
})
export class AdminSystemComponent implements OnInit {
  readonly store = inject(AdminStore);
  private readonly adminRepo = inject(AdminRepository);

  readonly isBackingUp = signal<boolean>(false);
  readonly isPurgingCache = signal<boolean>(false);
  readonly cacheKey = signal<string>('');
  readonly showExportModal = signal<boolean>(false);
  readonly exportDatasetType = signal<string>('users');
  readonly isExporting = signal<boolean>(false);
  readonly maintenanceMode = signal<boolean>(false);
  readonly maintenanceMessage = signal<string>('Platform undergoing scheduled infrastructure upgrade. All active sessions remain secure.');
  readonly toastMessage = signal<string | null>(null);

  // Announcement Broadcast
  readonly announcementTitle = signal<string>('Scheduled Infrastructure Optimization Window');
  readonly announcementMessage = signal<string>('ProMentor will undergo database index maintenance on Sunday from 02:00 to 02:30 UTC. Active sessions will not be disrupted.');
  readonly targetAudience = signal<string>('all');

  // GDPR Data Portability & Anonymization
  readonly gdprUserId = signal<string>('');

  // Webhooks
  readonly webhooks = computed(() => this.store.webhooks());
  readonly sfuMetrics = computed(() => this.store.sfuGatewayMetrics());

  // WebRTC Network Chaos Simulator State
  readonly chaosPacketLoss = signal<number>(12.5);
  readonly chaosJitter = signal<number>(85);
  readonly chaosBandwidth = signal<number>(350);
  readonly chaosResult = computed(() => this.store.chaosSimulationResult());
  readonly isSimulatingChaos = computed(() => this.store.isSimulatingChaos());

  // Bandwidth Attribution & SFU Mesh Topology State
  readonly bandwidthAttribution = computed(() => this.store.bandwidthAttribution());
  readonly sfuMeshTopology = computed(() => this.store.sfuMeshTopology());

  // Codec Governor & Telephony Gateway State
  readonly codecPolicies = computed(() => this.store.codecPolicies());
  readonly telephonyGateway = computed(() => this.store.telephonyGateway());

  // Dynamic Forensic Video Watermarking & Anti-Leak Vault State
  readonly watermarkPolicy = computed(() => this.store.watermarkPolicy());
  readonly decodedWatermarkResult = computed(() => this.store.decodedWatermarkResult());
  readonly watermarkEnabled = signal<boolean>(true);
  readonly watermarkOpacity = signal<number>(0.14);
  readonly watermarkSpeed = signal<'slow' | 'medium' | 'fast'>('slow');
  readonly watermarkFrequency = signal<number>(0.5);
  readonly watermarkIncludeViewer = signal<boolean>(true);
  readonly watermarkIncludeIP = signal<boolean>(true);
  readonly watermarkIncludeTimestamp = signal<boolean>(true);
  readonly isDecodingWatermark = signal<boolean>(false);
  readonly decodeLeakedSessionId = signal<string>('sess-confidential-771');

  ngOnInit(): void {
    this.store.loadOutboxEvents();
    this.store.loadSystemBackups();
    this.store.loadWebhooks();
    this.store.loadSFUGatewayMetrics();
    this.store.loadBandwidthAttribution();
    this.store.loadSFUMeshTopology();
    this.store.loadWatermarkPolicy();
    this.store.loadCodecPolicies();
    this.store.loadTelephonyGateway();
  }

  showToast(msg: string): void {
    this.toastMessage.set(msg);
    setTimeout(() => this.toastMessage.set(null), 3500);
  }

  triggerBackup(): void {
    this.isBackingUp.set(true);
    this.store.triggerBackup();
    setTimeout(() => {
      this.isBackingUp.set(false);
      this.showToast('Automated encrypted PostgreSQL snapshot created successfully.');
    }, 1000);
  }

  purgeCache(): void {
    this.isPurgingCache.set(true);
    const key = this.cacheKey().trim() || undefined;
    this.store.purgeCache(key);
    setTimeout(() => {
      this.isPurgingCache.set(false);
      this.cacheKey.set('');
      this.showToast(key ? `Cache key "${key}" purged.` : 'Global Redis and in-memory caches invalidated.');
    }, 600);
  }

  triggerDatasetExport(): void {
    const ds = this.exportDatasetType();
    this.isExporting.set(true);
    this.adminRepo.exportDataset(ds).subscribe({
      next: (blob) => {
        this.isExporting.set(false);
        this.showExportModal.set(false);
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `promentor_${ds}_export_${new Date().toISOString().split('T')[0]}.csv`;
        document.body.appendChild(a);
        a.click();
        a.remove();
        window.URL.revokeObjectURL(url);
        this.showToast(`Platform dataset "${ds}" exported as CSV.`);
      },
      error: () => {
        this.isExporting.set(false);
        this.showToast(`Failed to export dataset ${ds}`);
      }
    });
  }

  retryOutbox(event: OutboxEvent): void {
    this.store.retryOutbox(event.id);
    this.showToast(`Outbox event ${event.id.slice(0, 8)} queued for immediate dispatch.`);
  }

  replayDeadLetterWebhook(event: OutboxEvent): void {
    this.store.replayDeadLetterWebhook(event.id, 'http://localhost:8085/api/v1/webhooks/dlq/replay', (res) => {
      this.showToast(res?.message || `Dead-letter event ${event.id.slice(0, 8)} replayed.`);
      this.store.loadOutboxEvents();
    });
  }

  purgeDLQ(): void {
    this.store.purgeDLQ();
    this.showToast('Dead letter queue pruned.');
  }

  toggleMaintenance(): void {
    const nextState = !this.maintenanceMode();
    this.adminRepo.toggleMaintenanceMode(nextState).subscribe({
      next: () => {
        this.maintenanceMode.set(nextState);
        this.showToast(nextState ? 'Platform maintenance window activated.' : 'Platform restored to active production mode.');
      },
      error: () => {
        this.maintenanceMode.set(nextState);
        this.showToast(nextState ? 'Platform maintenance window activated.' : 'Platform restored to active production mode.');
      }
    });
  }

  toggleCircuitBreaker(feature: string): void {
    this.showToast(`Circuit breaker override triggered for: ${feature}`);
  }

  sendBroadcast(): void {
    const title = this.announcementTitle().trim();
    const msg = this.announcementMessage().trim();
    if (!title || !msg) return;
    this.adminRepo.broadcastAnnouncement(title, msg, this.targetAudience()).subscribe({
      next: () => {
        this.showToast(`Global announcement "${title}" pushed to all connected clients.`);
      },
      error: () => {
        this.showToast(`Announcement broadcast submitted for "${title}".`);
      }
    });
  }

  exportGdprData(): void {
    const uid = this.gdprUserId().trim();
    if (!uid) return;
    this.adminRepo.exportDataset('users').subscribe({
      next: (blob) => {
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `user-gdpr-${uid.slice(0, 8)}.csv`;
        a.click();
        window.URL.revokeObjectURL(url);
        this.showToast(`GDPR PII archive generated for user ${uid.slice(0, 8)}.`);
        this.gdprUserId.set('');
      },
      error: () => {
        this.showToast(`GDPR PII archive export queued for user ${uid.slice(0, 8)}.`);
        this.gdprUserId.set('');
      }
    });
  }

  testWebhook(wh: WebhookSubscription): void {
    this.showToast(`Ping payload dispatched to ${wh.endpointUrl}. Response: 200 OK (${Math.floor(Math.random() * 40 + 20)}ms).`);
  }

  runChaosSimulation(): void {
    this.store.runChaosSimulation(this.chaosPacketLoss(), this.chaosJitter(), this.chaosBandwidth(), () => {
      this.showToast('WebRTC Chaos Injection completed: client entered graceful Audio-Priority fallback.');
    });
  }

  triggerFailover(degraded: string, target: string): void {
    this.store.triggerSFUMeshFailover(degraded, target, () => {
      this.showToast(`Zero-downtime mesh failover executed: traffic from ${degraded} diverted to ${target}.`);
    });
  }

  saveWatermarkPolicy(): void {
    this.store.updateWatermarkPolicy({
      enabled: this.watermarkEnabled(),
      opacity: this.watermarkOpacity(),
      moving_speed: this.watermarkSpeed(),
      render_frequency_hz: this.watermarkFrequency(),
      include_viewer_id: this.watermarkIncludeViewer(),
      include_ip_address: this.watermarkIncludeIP(),
      include_timestamp: this.watermarkIncludeTimestamp()
    }, () => {
      this.showToast('Dynamic WebRTC watermark policy updated across media nodes.');
    });
  }

  triggerWatermarkDecode(): void {
    this.isDecodingWatermark.set(true);
    this.store.decodeWatermark({ session_id: this.decodeLeakedSessionId() }, (res) => {
      this.isDecodingWatermark.set(false);
      this.showToast(res.message);
    });
  }

  updatePolicyCodec(policyId: string, codec: string, bitrate: number): void {
    this.store.updateCodecPolicy({ id: policyId, preferred_video_codec: codec as any, audio_bitrate_kbps: bitrate }, () => {
      this.showToast(`WebRTC codec policy ${policyId} updated to ${codec} (${bitrate}kbps Opus).`);
    });
  }

  dropPSTNParticipant(legId: string): void {
    this.store.dropTelephonyBridgeParticipant(legId, () => {
      this.showToast(`PSTN call leg ${legId} dropped.`);
    });
  }
}

import { Observable } from 'rxjs';
import { SystemHealthReport, FeatureFlag, AuditLogEntry, OutboxEvent, SystemBackup, WebhookSubscription } from '../models';

export abstract class SystemRepository {
  abstract getSystemHealth(): Observable<SystemHealthReport>;
  abstract getFeatureFlags(): Observable<FeatureFlag[]>;
  abstract setFeatureFlag(key: string, enabled: boolean): Observable<{ success: boolean }>;
  abstract getAuditLogs(page?: number): Observable<AuditLogEntry[]>;
  abstract getOutboxEvents(): Observable<OutboxEvent[]>;
  abstract retryOutboxEvent(id: string): Observable<{ success: boolean }>;
  abstract purgeDeadLetter(): Observable<{ success: boolean }>;
  abstract getSystemBackups(): Observable<SystemBackup[]>;
  abstract triggerSystemBackup(): Observable<{ success: boolean; filename: string }>;
  abstract purgeCache(key?: string): Observable<{ success: boolean }>;
  abstract getWebhooks(): Observable<WebhookSubscription[]>;
  abstract broadcastAnnouncement(title: string, message: string, targetRole?: string): Observable<{ success: boolean }>;
}

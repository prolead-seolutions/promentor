import { Observable } from 'rxjs';
import { APIKey, CreateAPIKeyResponse, WebhookSubscription, WebhookDeliveryAttempt } from '../models/developer.model';

export abstract class DeveloperRepository {
  abstract listAPIKeys(): Observable<APIKey[]>;
  abstract createAPIKey(name: string): Observable<CreateAPIKeyResponse>;
  abstract deleteAPIKey(id: string): Observable<{ success: boolean }>;
  abstract listWebhooks(): Observable<WebhookSubscription[]>;
  abstract registerWebhook(targetUrl: string, eventTypes: string[]): Observable<WebhookSubscription>;
  abstract deleteWebhook(id: string): Observable<{ success: boolean }>;
  abstract listDeliveries(webhookId: string): Observable<WebhookDeliveryAttempt[]>;
}

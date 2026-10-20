import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { DeveloperRepository } from '../../domain/repositories/developer.repository';
import { APIKey, CreateAPIKeyResponse, WebhookSubscription, WebhookDeliveryAttempt } from '../../domain/models/developer.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiDeveloperRepository extends DeveloperRepository {
  private readonly api = inject(ApiClient);

  listAPIKeys(): Observable<APIKey[]> {
    return this.api.get<APIKey[]>('/api-keys');
  }

  createAPIKey(name: string): Observable<CreateAPIKeyResponse> {
    return this.api.post<CreateAPIKeyResponse>('/api-keys', { name });
  }

  deleteAPIKey(id: string): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>(`/api-keys/${id}`);
  }

  listWebhooks(): Observable<WebhookSubscription[]> {
    return this.api.get<WebhookSubscription[]>('/webhooks');
  }

  registerWebhook(targetUrl: string, eventTypes: string[]): Observable<WebhookSubscription> {
    return this.api.post<WebhookSubscription>('/webhooks', { targetUrl, eventTypes });
  }

  deleteWebhook(id: string): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>(`/webhooks/${id}`);
  }

  listDeliveries(webhookId: string): Observable<WebhookDeliveryAttempt[]> {
    return this.api.get<WebhookDeliveryAttempt[]>(`/webhooks/${webhookId}/deliveries`);
  }
}

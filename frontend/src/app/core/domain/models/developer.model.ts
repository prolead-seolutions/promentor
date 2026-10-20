export interface APIKey {
  id: string;
  name: string;
  keyPrefix: string;
  createdAt: string;
  lastUsedAt?: string;
  expiresAt?: string;
}

export interface CreateAPIKeyResponse {
  apiKey: APIKey;
  fullSecretKey: string;
}

export interface WebhookSubscription {
  id: string;
  targetUrl: string;
  eventTypes: string[];
  secretKey: string;
  active: boolean;
  createdAt: string;
}

export interface WebhookDeliveryAttempt {
  id: string;
  webhookId: string;
  eventType: string;
  responseStatusCode: number;
  success: boolean;
  attemptedAt: string;
  durationMs: number;
}

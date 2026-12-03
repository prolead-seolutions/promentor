export interface NotificationItem {
  id: string;
  userId: string;
  title: string;
  message: string;
  type: 'session' | 'payment' | 'message' | 'system' | 'milestone';
  isRead: boolean;
  actionUrl?: string;
  createdAt: string;
}

export interface PushSubscriptionPayload {
  endpoint: string;
  keys: {
    p256dh: string;
    auth: string;
  };
}

export interface NotificationPreferences {
  email_session_alert: boolean;
  email_marketing: boolean;
  push_session_alert: boolean;
  push_messages: boolean;
  sms_session_alert: boolean;
  slack_webhook_url: string;
  quiet_hours_enabled: boolean;
  quiet_hours_start_utc: string;
  quiet_hours_end_utc: string;
}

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

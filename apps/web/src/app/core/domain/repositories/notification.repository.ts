import { Observable } from 'rxjs';
import { NotificationItem, PushSubscriptionPayload, NotificationPreferences } from '../models/notification.model';

export abstract class NotificationRepository {
  abstract getNotifications(): Observable<NotificationItem[]>;
  abstract getUnreadCount(): Observable<{ unreadCount: number }>;
  abstract markAsRead(id: string): Observable<{ success: boolean }>;
  abstract markAllAsRead(): Observable<{ success: boolean }>;
  abstract subscribePush(payload: PushSubscriptionPayload): Observable<{ success: boolean }>;
  abstract unsubscribePush(endpoint: string): Observable<{ success: boolean }>;
  abstract getPreferences(): Observable<NotificationPreferences>;
  abstract updatePreferences(prefs: NotificationPreferences): Observable<NotificationPreferences>;
}

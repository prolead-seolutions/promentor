import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';
import { NotificationRepository } from '../../domain/repositories/notification.repository';
import { NotificationItem, PushSubscriptionPayload, NotificationPreferences } from '../../domain/models/notification.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiNotificationRepository extends NotificationRepository {
  private readonly api = inject(ApiClient);

  getNotifications(): Observable<NotificationItem[]> {
    return this.api.get<any>('/notifications').pipe(
      map(res => {
        const rawList = Array.isArray(res) ? res : (res?.notifications || []);
        return rawList.map((n: any) => ({
          id: n.id,
          userId: n.user_id || n.userId || '',
          title: n.title,
          message: n.message,
          type: n.type || 'system',
          isRead: n.is_read ?? n.isRead ?? false,
          actionUrl: n.data || n.actionUrl || '',
          createdAt: typeof n.created_at === 'string' ? n.created_at : (n.createdAt || new Date().toISOString())
        }));
      })
    );
  }

  getUnreadCount(): Observable<{ unreadCount: number }> {
    return this.api.get<any>('/notifications/unread-count').pipe(
      map(res => ({ unreadCount: res?.unread_count ?? res?.unreadCount ?? 0 }))
    );
  }

  markAsRead(id: string): Observable<{ success: boolean }> {
    return this.api.patch<{ success: boolean }>(`/notifications/${id}/read`, {});
  }

  markAllAsRead(): Observable<{ success: boolean }> {
    return this.api.patch<{ success: boolean }>('/notifications/read-all', {});
  }

  subscribePush(payload: PushSubscriptionPayload): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>('/notifications/push/subscribe', payload);
  }

  unsubscribePush(endpoint: string): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>('/notifications/push/unsubscribe', { params: { endpoint } });
  }

  getPreferences(): Observable<NotificationPreferences> {
    return this.api.get<NotificationPreferences>('/notifications/preferences');
  }

  updatePreferences(prefs: NotificationPreferences): Observable<NotificationPreferences> {
    return this.api.put<NotificationPreferences>('/notifications/preferences', prefs);
  }
}


import { Component, OnInit, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Router } from '@angular/router';
import { AppStore } from '@presentation/state/app.store';
import { NotificationRepository } from '@core/domain/repositories/notification.repository';
import { NotificationPreferences } from '@core/domain/models/notification.model';

interface NotificationItem {
  id: string;
  title: string;
  message: string;
  timeAgo: string;
  read: boolean;
  category: 'sessions' | 'messages' | 'account';
  iconClass: 'q-blue' | 'q-gold' | 'q-navy' | 'q-ok';
  route: string;
}

@Component({
  selector: 'app-notifications',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './notifications.component.html',
  styleUrl: './notifications.component.scss'
})
export class NotificationsComponent implements OnInit {
  private readonly router = inject(Router);
  private readonly store = inject(AppStore);
  private readonly notifRepo = inject(NotificationRepository);

  activeTab: 'all' | 'sessions' | 'messages' | 'account' | 'preferences' = 'all';
  notifications: NotificationItem[] = [];
  loading = false;
  prefsSaving = false;
  saveMsg = '';

  prefs: NotificationPreferences = {
    email_session_alert: true,
    email_marketing: false,
    push_session_alert: true,
    push_messages: true,
    sms_session_alert: false,
    slack_webhook_url: '',
    quiet_hours_enabled: false,
    quiet_hours_start_utc: '22:00',
    quiet_hours_end_utc: '08:00'
  };

  ngOnInit(): void {
    this.loadNotifications();
    this.loadPreferences();
  }

  loadPreferences(): void {
    this.notifRepo.getPreferences().subscribe({
      next: (p) => {
        if (p) this.prefs = { ...this.prefs, ...p };
      },
      error: () => {}
    });
  }

  savePreferences(): void {
    this.prefsSaving = true;
    this.saveMsg = '';
    this.notifRepo.updatePreferences(this.prefs).subscribe({
      next: () => {
        this.prefsSaving = false;
        this.saveMsg = 'Preferences saved successfully!';
        setTimeout(() => (this.saveMsg = ''), 3000);
      },
      error: () => {
        this.prefsSaving = false;
        this.saveMsg = 'Failed to save preferences.';
      }
    });
  }

  loadNotifications(): void {
    this.loading = true;
    this.notifRepo.getNotifications().subscribe({
      next: (items) => {
        this.loading = false;
        this.notifications = (items || []).map(item => {
          let cat: 'sessions' | 'messages' | 'account' = 'account';
          let icon: 'q-blue' | 'q-gold' | 'q-navy' | 'q-ok' = 'q-navy';
          let route = '/member/dashboard';

          if (item.type === 'session') {
            cat = 'sessions';
            icon = 'q-blue';
            route = '/member/sessions';
          } else if (item.type === 'message') {
            cat = 'messages';
            icon = 'q-gold';
            route = '/member/messages';
          } else if (item.type === 'milestone') {
            cat = 'sessions';
            icon = 'q-ok';
            route = '/member/tasks';
          }

          const timeStr = item.createdAt ? new Date(item.createdAt).toLocaleDateString([], { month: 'short', day: 'numeric' }) : 'Recently';

          return {
            id: item.id,
            title: item.title,
            message: item.message,
            timeAgo: timeStr,
            read: item.isRead,
            category: cat,
            iconClass: icon,
            route: item.actionUrl || route
          };
        });
      },
      error: () => {
        this.loading = false;
      }
    });
  }

  get unreadCount(): number {
    return this.notifications.filter(n => !n.read).length;
  }

  get filteredNotifications(): NotificationItem[] {
    if (this.activeTab === 'all') return this.notifications;
    return this.notifications.filter(n => n.category === this.activeTab);
  }

  markAllRead(): void {
    this.notifRepo.markAllAsRead().subscribe();
    this.notifications.forEach(n => (n.read = true));
    this.store.markAllNotificationsRead();
  }

  onItemClick(n: NotificationItem): void {
    if (!n.read) {
      n.read = true;
      this.notifRepo.markAsRead(n.id).subscribe();
    }
    if (n.route) {
      this.router.navigateByUrl(n.route);
    }
  }
}

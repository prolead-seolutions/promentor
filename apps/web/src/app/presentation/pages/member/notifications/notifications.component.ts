import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Router } from '@angular/router';
import { finalize, timeout } from 'rxjs/operators';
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

  activeTab = signal<'all' | 'sessions' | 'messages' | 'account' | 'preferences'>('all');
  notifications = signal<NotificationItem[]>([]);
  loading = signal<boolean>(false);
  loadError = signal<string>('');
  prefsSaving = signal<boolean>(false);
  saveMsg = signal<string>('');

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
    this.prefsSaving.set(true);
    this.saveMsg.set('');
    this.notifRepo.updatePreferences(this.prefs).subscribe({
      next: () => {
        this.prefsSaving.set(false);
        this.saveMsg.set('Preferences saved successfully!');
        setTimeout(() => this.saveMsg.set(''), 3000);
      },
      error: () => {
        this.prefsSaving.set(false);
        this.saveMsg.set('Failed to save preferences.');
      }
    });
  }

  loadNotifications(): void {
    this.loading.set(true);
    this.loadError.set('');
    this.notifRepo.getNotifications().pipe(
      timeout(10000),
      finalize(() => this.loading.set(false))
    ).subscribe({
      next: (items) => {
        const mapped = (items || []).map(item => {
          let cat: 'sessions' | 'messages' | 'account' = 'account';
          let icon: 'q-blue' | 'q-gold' | 'q-navy' | 'q-ok' = 'q-navy';
          let route = '/mentee/dashboard';

          if (item.type === 'session') {
            cat = 'sessions';
            icon = 'q-blue';
            route = '/mentee/sessions';
          } else if (item.type === 'message') {
            cat = 'messages';
            icon = 'q-gold';
            route = '/mentee/messages';
          } else if (item.type === 'milestone') {
            cat = 'sessions';
            icon = 'q-ok';
            route = '/mentee/tasks';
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
        this.notifications.set(mapped);
      },
      error: (err) => {
        this.loadError.set(err?.error?.error || 'Could not load notifications. Please check your connection and try again.');
      }
    });
  }

  readonly unreadCount = computed(() => this.notifications().filter(n => !n.read).length);

  readonly filteredNotifications = computed(() => {
    const tab = this.activeTab();
    const list = this.notifications();
    if (tab === 'all') return list;
    return list.filter(n => n.category === tab);
  });

  markAllRead(): void {
    this.notifRepo.markAllAsRead().subscribe({ error: () => {} });
    this.notifications.update(list => list.map(n => ({ ...n, read: true })));
    this.store.markAllNotificationsRead();
  }

  onItemClick(n: NotificationItem): void {
    if (!n.read) {
      this.notifications.update(list => list.map(item => (item.id === n.id ? { ...item, read: true } : item)));
      this.notifRepo.markAsRead(n.id).subscribe({ error: () => {} });
    }
    if (n.route) {
      this.router.navigateByUrl(n.route);
    }
  }
}

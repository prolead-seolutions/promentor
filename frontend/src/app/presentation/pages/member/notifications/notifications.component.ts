import { Component, OnInit, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router } from '@angular/router';
import { AppStore } from '@presentation/state/app.store';
import { NotificationRepository } from '@core/domain/repositories/notification.repository';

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
  imports: [CommonModule],
  templateUrl: './notifications.component.html',
  styleUrl: './notifications.component.scss'
})
export class NotificationsComponent implements OnInit {
  private readonly router = inject(Router);
  private readonly store = inject(AppStore);
  private readonly notifRepo = inject(NotificationRepository);

  activeTab: 'all' | 'sessions' | 'messages' | 'account' = 'all';
  notifications: NotificationItem[] = [];
  loading = false;

  ngOnInit(): void {
    this.loadNotifications();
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

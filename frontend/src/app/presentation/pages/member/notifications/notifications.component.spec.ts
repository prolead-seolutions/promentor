import { ComponentFixture, TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { describe, it, expect, beforeEach, vi } from 'vitest';
import { NotificationsComponent } from './notifications.component';
import { NotificationRepository } from '@core/domain/repositories/notification.repository';
import { AppStore } from '@presentation/state/app.store';
import { Router } from '@angular/router';

describe('NotificationsComponent', () => {
  let component: NotificationsComponent;
  let fixture: ComponentFixture<NotificationsComponent>;
  let mockNotifRepo: any;
  let mockStore: any;
  let mockRouter: any;

  beforeEach(async () => {
    mockNotifRepo = {
      getNotifications: vi.fn().mockReturnValue(of([
        {
          id: 'n-1',
          userId: 'u-1',
          title: 'Session Reminder',
          message: 'Starts in 15 minutes',
          type: 'session',
          isRead: false,
          actionUrl: '/member/sessions',
          createdAt: new Date().toISOString()
        },
        {
          id: 'n-2',
          userId: 'u-1',
          title: 'New Feedback',
          message: 'Review received',
          type: 'message',
          isRead: true,
          actionUrl: '/member/messages',
          createdAt: new Date().toISOString()
        }
      ])),
      getPreferences: vi.fn().mockReturnValue(of({
        email_session_alert: true,
        email_marketing: false,
        push_session_alert: true,
        push_messages: true,
        sms_session_alert: false,
        slack_webhook_url: 'https://hooks.slack.com/services/test',
        quiet_hours_enabled: true,
        quiet_hours_start_utc: '23:00',
        quiet_hours_end_utc: '07:00'
      })),
      updatePreferences: vi.fn().mockReturnValue(of({ success: true })),
      markAsRead: vi.fn().mockReturnValue(of({ success: true })),
      markAllAsRead: vi.fn().mockReturnValue(of({ success: true }))
    };

    mockStore = {
      markAllNotificationsRead: vi.fn()
    };

    mockRouter = {
      navigateByUrl: vi.fn()
    };

    await TestBed.configureTestingModule({
      imports: [NotificationsComponent],
      providers: [
        { provide: NotificationRepository, useValue: mockNotifRepo },
        { provide: AppStore, useValue: mockStore },
        { provide: Router, useValue: mockRouter }
      ]
    }).compileComponents();

    fixture = TestBed.createComponent(NotificationsComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should initialize and load notifications and preferences', () => {
    expect(component).toBeTruthy();
    expect(component.notifications.length).toBe(2);
    expect(component.unreadCount).toBe(1);
    expect(component.prefs.slack_webhook_url).toBe('https://hooks.slack.com/services/test');
    expect(component.prefs.quiet_hours_enabled).toBe(true);
  });

  it('should filter notifications by tab correctly', () => {
    component.activeTab = 'sessions';
    expect(component.filteredNotifications.length).toBe(1);
    expect(component.filteredNotifications[0].category).toBe('sessions');

    component.activeTab = 'messages';
    expect(component.filteredNotifications.length).toBe(1);
    expect(component.filteredNotifications[0].category).toBe('messages');

    component.activeTab = 'all';
    expect(component.filteredNotifications.length).toBe(2);
  });

  it('should mark all notifications as read', () => {
    component.markAllRead();
    expect(mockNotifRepo.markAllAsRead).toHaveBeenCalled();
    expect(mockStore.markAllNotificationsRead).toHaveBeenCalled();
    expect(component.unreadCount).toBe(0);
  });

  it('should save updated preferences', () => {
    component.prefs.email_marketing = true;
    component.savePreferences();
    expect(mockNotifRepo.updatePreferences).toHaveBeenCalledWith(component.prefs);
    expect(component.saveMsg).toBe('Preferences saved successfully!');
  });
});

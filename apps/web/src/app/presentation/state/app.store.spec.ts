import { TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { AppStore } from './app.store';
import { SwitchRoleUseCase, GetCurrentUserUseCase } from '../../core/usecases/auth/auth.usecases';
import { NotificationRepository } from '../../core/domain/repositories/notification.repository';
import { User } from '../../core/domain/models/user.model';

describe('AppStore', () => {
  let store: AppStore;
  let mockSwitchRoleUseCase: { execute: ReturnType<typeof vi.fn> };
  let mockGetCurrentUserUseCase: { execute: ReturnType<typeof vi.fn> };
  let mockNotifRepo: {
    getNotifications: ReturnType<typeof vi.fn>;
    markAllAsRead: ReturnType<typeof vi.fn>;
  };

  beforeEach(() => {
    localStorage.clear();

    mockSwitchRoleUseCase = { execute: vi.fn() };
    mockGetCurrentUserUseCase = { execute: vi.fn().mockReturnValue(of(null)) };
    mockNotifRepo = {
      getNotifications: vi.fn().mockReturnValue(of([])),
      markAllAsRead: vi.fn().mockReturnValue(of({ success: true }))
    };

    TestBed.configureTestingModule({
      providers: [
        AppStore,
        { provide: SwitchRoleUseCase, useValue: mockSwitchRoleUseCase },
        { provide: GetCurrentUserUseCase, useValue: mockGetCurrentUserUseCase },
        { provide: NotificationRepository, useValue: mockNotifRepo }
      ]
    });

    store = TestBed.inject(AppStore);
  });

  afterEach(() => {
    localStorage.clear();
  });

  it('should initialize with default or stored user', () => {
    expect(store.currentUser()).toBeDefined();
    expect(store.currentRole()).toBe('mentee');
  });

  it('should switch role and update current user role', () => {
    const updatedUser: User = {
      id: 'usr_mentor_42',
      name: 'Dr. Sarah Connor',
      email: 'sarah@promentor.io',
      role: 'mentor',
      title: 'Principal Systems Architect',
      company: 'Cyberdyne',
      avatarUrl: '/avatars/sarah.jpg',
      goals: ['Distributed Systems'],
      joinedAt: '2026-01-01'
    };

    mockSwitchRoleUseCase.execute.mockReturnValue(of(updatedUser));

    store.switchRole('mentor');

    expect(mockSwitchRoleUseCase.execute).toHaveBeenCalledWith('mentor');
    expect(store.currentUser().name).toBe('Dr. Sarah Connor');
    expect(store.currentRole()).toBe('mentor');
  });

  it('should manage booking intent lifecycle via signals', () => {
    const intent = {
      mentorId: 'm-123',
      mentorName: 'Alan Turing',
      topic: 'Algorithms and Cryptanalysis',
      durationMinutes: 45,
      date: '2026-11-01',
      time: '14:00',
      price: 150
    };

    store.bookingIntent.set(intent);
    expect(store.bookingIntent()).toEqual(intent);

    store.bookingIntent.set(null);
    expect(store.bookingIntent()).toBeNull();
  });

  it('should compute unread notification count and mark all read', () => {
    store.notifications.set([
      { id: 'n1', title: 'Session Confirmed', message: 'Ready', timeAgo: 'Today', read: false, type: 'session' },
      { id: 'n2', title: 'New Message', message: 'Hello', timeAgo: 'Yesterday', read: true, type: 'system' },
      { id: 'n3', title: 'Review Received', message: '5 stars', timeAgo: '2d ago', read: false, type: 'system' }
    ]);

    expect(store.unreadCount()).toBe(2);

    store.markAllNotificationsRead();

    expect(mockNotifRepo.markAllAsRead).toHaveBeenCalled();
    expect(store.unreadCount()).toBe(0);
  });

  it('should toggle mobile menu drawer', () => {
    expect(store.mobileMenuOpen()).toBe(false);

    store.toggleMobileMenu();
    expect(store.mobileMenuOpen()).toBe(true);

    store.closeMobileMenu();
    expect(store.mobileMenuOpen()).toBe(false);
  });
});

import { TestBed } from '@angular/core/testing';
import { Router, RouterStateSnapshot, ActivatedRouteSnapshot } from '@angular/router';
import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { AppStore } from '@presentation/state/app.store';
import { authGuard, roleGuard, mentorApprovalGuard } from './auth.guard';
import { User } from '../../domain/models/user.model';
import { AuthRepository } from '../../domain/repositories/auth.repository';
import { UserRepository } from '../../domain/repositories/user.repository';
import { NotificationRepository } from '../../domain/repositories/notification.repository';
import { of } from 'rxjs';

describe('Auth & Mentor Guards', () => {
  let router: Router;
  let store: AppStore;

  const mockSnapshot = (url: string): [ActivatedRouteSnapshot, RouterStateSnapshot] => [
    {} as ActivatedRouteSnapshot,
    { url } as RouterStateSnapshot
  ];

  beforeEach(() => {
    localStorage.clear();
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        {
          provide: AuthRepository,
          useValue: {
            getCurrentUser: () => of(null),
            switchRole: (role: any) => of({ id: 'u1', role } as any)
          }
        },
        {
          provide: UserRepository,
          useValue: {
            getMe: () => of({} as any)
          }
        },
        {
          provide: NotificationRepository,
          useValue: {
            getNotifications: () => of([])
          }
        }
      ]
    });

    router = TestBed.inject(Router);
    store = TestBed.inject(AppStore);
  });

  afterEach(() => {
    localStorage.clear();
  });

  describe('authGuard', () => {
    it('redirects to /login if no token in localStorage', () => {
      const [route, state] = mockSnapshot('/mentor/dashboard');
      const result = TestBed.runInInjectionContext(() => authGuard(route, state));
      expect(result).not.toBe(true);
      expect((result as any).toString()).toContain('/login');
    });

    it('allows access when token exists in localStorage', () => {
      localStorage.setItem('pm_auth_token', 'valid-jwt');
      const [route, state] = mockSnapshot('/mentor/dashboard');
      const result = TestBed.runInInjectionContext(() => authGuard(route, state));
      expect(result).toBe(true);
    });
  });

  describe('mentorApprovalGuard', () => {
    it('redirects to /login if unauthenticated', () => {
      const [route, state] = mockSnapshot('/mentor/dashboard');
      const result = TestBed.runInInjectionContext(() => mentorApprovalGuard(route, state));
      expect(result).not.toBe(true);
      expect((result as any).toString()).toContain('/login');
    });

    it('allows admins to bypass mentor approval requirement', () => {
      localStorage.setItem('pm_auth_token', 'admin-jwt');
      store.currentUser.set({
        id: 'admin-1',
        email: 'admin@promentor.io',
        name: 'Super Admin',
        role: 'admin',
        title: 'Platform Admin',
        avatarUrl: '',
        joinedAt: '2026-01-01',
        isMentorApproved: false
      });

      const [route, state] = mockSnapshot('/mentor/dashboard');
      const result = TestBed.runInInjectionContext(() => mentorApprovalGuard(route, state));
      expect(result).toBe(true);
    });

    it('allows mentees through without mentor approval restrictions', () => {
      localStorage.setItem('pm_auth_token', 'mentee-jwt');
      store.currentUser.set({
        id: 'mentee-1',
        email: 'mentee@promentor.io',
        name: 'Jane Mentee',
        role: 'mentee',
        title: 'Junior Engineer',
        avatarUrl: '',
        joinedAt: '2026-01-01',
        isMentorApproved: false
      });

      const [route, state] = mockSnapshot('/mentee/dashboard');
      const result = TestBed.runInInjectionContext(() => mentorApprovalGuard(route, state));
      expect(result).toBe(true);
    });

    it('redirects mentor to /mentor/profile if profile is incomplete', () => {
      localStorage.setItem('pm_auth_token', 'mentor-jwt');
      store.currentUser.set({
        id: 'mentor-1',
        email: 'new@mentor.io',
        name: 'Platform Mentee',
        role: 'mentor',
        title: 'Engineering Mentee',
        avatarUrl: '',
        joinedAt: '2026-10-18',
        profileComplete: false,
        isMentorApproved: false
      });

      const [route, state] = mockSnapshot('/mentor/dashboard');
      const result = TestBed.runInInjectionContext(() => mentorApprovalGuard(route, state));
      expect(result).not.toBe(true);
      expect((result as any).toString()).toContain('/mentor/profile');
    });

    it('redirects unapproved mentor with complete profile to /mentor/submitted', () => {
      localStorage.setItem('pm_auth_token', 'mentor-jwt');
      store.currentUser.set({
        id: 'mentor-2',
        email: 'vetting@mentor.io',
        name: 'Alex Rivera',
        role: 'mentor',
        title: 'Staff Distributed Systems Engineer',
        company: 'Stripe',
        avatarUrl: '',
        joinedAt: '2026-10-18',
        profileComplete: true,
        isMentorApproved: false,
        applicationStatus: 'pending'
      });

      const [route, state] = mockSnapshot('/mentor/dashboard');
      const result = TestBed.runInInjectionContext(() => mentorApprovalGuard(route, state));
      expect(result).not.toBe(true);
      expect((result as any).toString()).toContain('/mentor/submitted');
    });

    it('allows approved mentor full access to active mentor workspaces', () => {
      localStorage.setItem('pm_auth_token', 'mentor-jwt');
      store.currentUser.set({
        id: 'mentor-3',
        email: 'approved@mentor.io',
        name: 'Sarah Connor',
        role: 'mentor',
        title: 'Principal Architect',
        company: 'Google',
        avatarUrl: '',
        joinedAt: '2026-10-18',
        profileComplete: true,
        isMentorApproved: true,
        applicationStatus: 'approved'
      });

      const [route, state] = mockSnapshot('/mentor/dashboard');
      const result = TestBed.runInInjectionContext(() => mentorApprovalGuard(route, state));
      expect(result).toBe(true);
    });
  });
});

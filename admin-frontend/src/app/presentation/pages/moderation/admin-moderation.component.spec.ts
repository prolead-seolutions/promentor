import { ComponentFixture, TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { signal } from '@angular/core';
import { describe, it, expect, beforeEach, vi } from 'vitest';
import { AdminModerationComponent } from './admin-moderation.component';
import { AdminStore } from '../../../core/state/admin.store';
import { AdminRepository } from '../../../core/domain/repositories/admin.repository';

describe('AdminModerationComponent', () => {
  let component: AdminModerationComponent;
  let fixture: ComponentFixture<AdminModerationComponent>;
  let mockStore: any;
  let mockAdminRepo: any;

  const mockModerationList = [
    {
      id: 'mod-1',
      contentType: 'review',
      contentId: 'rev-101',
      authorName: 'Alex Mercer',
      flagReason: 'Profanity detected in review body',
      severity: 'medium',
      status: 'pending',
      createdAt: '2026-11-20T10:00:00Z'
    },
    {
      id: 'mod-2',
      contentType: 'profile_bio',
      contentId: 'prof-202',
      authorName: 'Fake Mentor',
      flagReason: 'Spam link to external scam site',
      severity: 'high',
      status: 'resolved',
      createdAt: '2026-11-19T08:00:00Z'
    }
  ];

  const mockDisputes = [
    {
      id: 'disp-1',
      sessionId: 'sess-1',
      menteeName: 'Jane Mentee',
      mentorName: 'John Mentor',
      amountCents: 15000,
      reason: 'Mentor no-show after 20 minutes',
      status: 'open'
    }
  ];

  beforeEach(async () => {
    mockStore = {
      stats: signal({
        totalUsers: 100,
        totalMentors: 25,
        totalMentees: 75,
        totalSessions: 120,
        activeDisputes: 1,
        totalEscrowHeldCents: 500000
      }),
      contentModeration: signal(mockModerationList),
      fraudAlerts: signal([]),
      flaggedMessages: signal([]),
      piiAlerts: signal([]),
      livenessAudits: signal([]),
      loadModeration: vi.fn(),
      loadFraudAlerts: vi.fn(),
      loadFlaggedMessages: vi.fn(),
      loadPIIAlerts: vi.fn(),
      loadLivenessAudits: vi.fn()
    };

    mockAdminRepo = {
      getDisputes: vi.fn().mockReturnValue(of(mockDisputes)),
      getIdentityVerifications: vi.fn().mockReturnValue(of([])),
      arbitrateDispute: vi.fn().mockReturnValue(of({ success: true }))
    };

    await TestBed.configureTestingModule({
      imports: [AdminModerationComponent],
      providers: [
        { provide: AdminStore, useValue: mockStore },
        { provide: AdminRepository, useValue: mockAdminRepo }
      ]
    }).compileComponents();

    fixture = TestBed.createComponent(AdminModerationComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should initialize and load moderation queues and disputes', () => {
    expect(mockStore.loadModeration).toHaveBeenCalled();
    expect(mockStore.loadFraudAlerts).toHaveBeenCalled();
    expect(mockAdminRepo.getDisputes).toHaveBeenCalled();
    expect(mockAdminRepo.getIdentityVerifications).toHaveBeenCalled();
    expect(component.disputes().length).toBe(1);
  });

  it('should filter content moderation items by status', () => {
    // Default status is 'pending'
    expect(component.selectedStatus()).toBe('pending');
    expect(component.pendingModeration().length).toBe(1);
    expect(component.pendingModeration()[0].id).toBe('mod-1');

    // Switch to 'all'
    component.selectedStatus.set('all');
    expect(component.pendingModeration().length).toBe(2);
  });

  it('should arbitrate dispute and trigger admin repository', () => {
    component.arbitrateDispute('disp-1', 'resolved_mentee', 15000);

    expect(mockAdminRepo.arbitrateDispute).toHaveBeenCalledWith('disp-1', 'resolved_mentee', 15000);
    expect(component.toastMessage()).toContain('Dispute disp-1 resolved');
  });
});

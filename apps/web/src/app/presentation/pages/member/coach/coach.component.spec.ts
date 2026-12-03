import { ComponentFixture, TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { describe, it, expect, beforeEach, vi } from 'vitest';
import { CoachComponent } from './coach.component';
import { UserRepository } from '@core/domain/repositories/user.repository';
import { SessionRepository } from '@core/domain/repositories/session.repository';
import { GoalTaskRepository } from '@core/domain/repositories/goal-task.repository';
import { ApiClient } from '@core/infrastructure/api/api-client.service';
import { AppStore } from '@presentation/state/app.store';
import { signal } from '@angular/core';

describe('CoachComponent', () => {
  let component: CoachComponent;
  let fixture: ComponentFixture<CoachComponent>;
  let mockApi: any;
  let mockUserRepo: any;
  let mockSessionRepo: any;
  let mockGoalRepo: any;
  let mockStore: any;

  beforeEach(async () => {
    mockApi = {
      post: vi.fn().mockReturnValue(of({
        reply: 'Grounded AI feedback for executive promotion.',
        track: 'roleplay',
        key_moments: ['Executive pushback'],
        action_items: ['Prepare 3-point bragsheet']
      }))
    };

    mockUserRepo = {
      getProfile: vi.fn().mockReturnValue(of({}))
    };

    mockSessionRepo = {
      getSessions: vi.fn().mockReturnValue(of([]))
    };

    mockGoalRepo = {
      listTasks: vi.fn().mockReturnValue(of([])),
      getGoalTasks: vi.fn().mockReturnValue(of([]))
    };

    mockStore = {
      currentUser: signal({ id: 'u-1', email: 'test@example.com' })
    };

    await TestBed.configureTestingModule({
      imports: [CoachComponent],
      providers: [
        { provide: ApiClient, useValue: mockApi },
        { provide: UserRepository, useValue: mockUserRepo },
        { provide: SessionRepository, useValue: mockSessionRepo },
        { provide: GoalTaskRepository, useValue: mockGoalRepo },
        { provide: AppStore, useValue: mockStore }
      ]
    }).compileComponents();

    fixture = TestBed.createComponent(CoachComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should initialize with default roleplay track', () => {
    expect(component).toBeTruthy();
    expect(component.activeTrack()).toBe('roleplay');
    expect(component.tracks.length).toBeGreaterThanOrEqual(3);
  });

  it('should switch coaching tracks', () => {
    component.selectTrack('rfc');
    expect(component.activeTrack()).toBe('rfc');
  });

  it('should send user message to live backend copilot and receive grounded response', () => {
    component.inputText = 'How do I answer why now?';
    component.onSend();

    expect(mockApi.post).toHaveBeenCalledWith(
      '/sessions/ai-copilot/chat',
      expect.objectContaining({
        message: 'How do I answer why now?',
        track: 'roleplay'
      })
    );

    const msgs = component.messages();
    const lastMsg = msgs[msgs.length - 1];
    expect(lastMsg.sender).toBe('coach');
    expect(lastMsg.text).toBe('Grounded AI feedback for executive promotion.');
  });
});

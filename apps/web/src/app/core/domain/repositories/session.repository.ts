import { Observable } from 'rxjs';
import {
  MentorshipSession,
  SessionStatus,
  BookSessionRequest,
  BookRecurringRequest,
  SessionAgenda,
  SessionAgendaItem,
  SessionWorkspace,
  WorkspaceRunRequest,
  WorkspaceRunResult,
  SessionPrework,
  SessionGoal,
  SessionNote,
  KeyMoment,
  QuickFeedback,
  MentorAvailabilitySlot,
  CancellationPolicy,
  CoMentorSplit,
  CreateGroupSessionPayload,
  GroupSessionItem,
  SessionParticipantItem
} from '../models/session.model';

export abstract class SessionRepository {
  // Core Sessions
  abstract getSessions(userId?: string, role?: string): Observable<MentorshipSession[]>;
  abstract getSessionById(id: string): Observable<MentorshipSession | null>;
  abstract bookSession(request: BookSessionRequest): Observable<MentorshipSession>;
  abstract bookRecurringSeries(request: BookRecurringRequest): Observable<MentorshipSession[]>;
  abstract updateSessionStatus(sessionId: string, status: SessionStatus): Observable<MentorshipSession>;
  abstract rescheduleSession(sessionId: string, newDate: string): Observable<MentorshipSession>;
  abstract getCalendarICS(sessionId: string): Observable<string>;
  abstract joinGroupSession(sessionId: string): Observable<{ success: boolean }>;
  abstract getParticipants(sessionId: string): Observable<{ id: string; name: string; avatarUrl: string }[]>;
  abstract processPayment(sessionId: string, paymentMethodId: string): Observable<any>;
  abstract completeSession(sessionId: string, rating?: number, reviewText?: string): Observable<MentorshipSession>;
  abstract updateSessionNotes(sessionId: string, notes: string): Observable<MentorshipSession>;

  // Agenda & Collaborative Workspace
  abstract getAgenda(sessionId: string): Observable<SessionAgenda>;
  abstract saveAgenda(sessionId: string, items: SessionAgendaItem[]): Observable<SessionAgenda>;
  abstract completeAgendaItem(sessionId: string, itemId: string, completed: boolean): Observable<SessionAgendaItem>;
  abstract getWorkspace(sessionId: string): Observable<SessionWorkspace>;
  abstract saveWorkspace(sessionId: string, content: string, language: string): Observable<SessionWorkspace>;
  abstract executeCode(sessionId: string, request: WorkspaceRunRequest): Observable<WorkspaceRunResult>;

  // Prework, Goals, Notes & Vector Insights
  abstract getPrework(sessionId: string): Observable<SessionPrework>;
  abstract savePrework(sessionId: string, prework: SessionPrework): Observable<SessionPrework>;
  abstract getGoals(sessionId: string): Observable<SessionGoal[]>;
  abstract setGoals(sessionId: string, goals: SessionGoal[]): Observable<SessionGoal[]>;
  abstract scoreGoal(sessionId: string, goalId: string, score: number, feedback?: string): Observable<SessionGoal>;
  abstract getNotes(sessionId: string): Observable<SessionNote[]>;
  abstract saveNote(sessionId: string, content: string, isPrivate: boolean): Observable<SessionNote>;
  abstract searchNotes(query: string): Observable<SessionNote[]>;
  abstract getKeyMoments(sessionId: string): Observable<KeyMoment[]>;

  // Quick Feedback & Recording Consent
  abstract getQuickFeedback(sessionId: string): Observable<QuickFeedback>;
  abstract submitQuickFeedback(sessionId: string, feedback: QuickFeedback): Observable<{ success: boolean }>;
  abstract getRecordingConsent(sessionId: string): Observable<{ consented: boolean }>;
  abstract setRecordingConsent(sessionId: string, consented: boolean): Observable<{ success: boolean }>;

  // Availability & Cancellation Policy
  abstract getAvailability(mentorId?: string): Observable<MentorAvailabilitySlot[]>;
  abstract setAvailability(slots: MentorAvailabilitySlot[]): Observable<MentorAvailabilitySlot[]>;
  abstract getFullAvailability(mentorId?: string): Observable<any>;
  abstract saveWeeklyAvailability(req: any): Observable<any>;
  abstract getAvailabilityOverrides(mentorId?: string): Observable<any[]>;
  abstract addAvailabilityOverride(override: any): Observable<any>;
  abstract deleteAvailabilityOverride(id: string): Observable<any>;
  abstract getCancellationPolicy(mentorId: string): Observable<CancellationPolicy>;
  abstract setCancellationPolicy(policy: CancellationPolicy): Observable<CancellationPolicy>;

  // Co-mentor Revenue Split
  abstract getCoMentorSplit(sessionId: string): Observable<CoMentorSplit>;
  abstract setCoMentorSplit(sessionId: string, split: CoMentorSplit): Observable<CoMentorSplit>;

  // Two-Way Calendar Sync
  abstract getCalendarSyncSettings(): Observable<any>;
  abstract updateCalendarSyncSettings(settings: any): Observable<any>;

  // Group Sessions
  abstract createGroupSession(payload: CreateGroupSessionPayload): Observable<GroupSessionItem>;
  abstract listGroupSessions(mentorId?: string): Observable<GroupSessionItem[]>;
  abstract leaveGroupSession(sessionId: string): Observable<{ message: string }>;
  abstract getSessionParticipants(sessionId: string): Observable<SessionParticipantItem[]>;
}

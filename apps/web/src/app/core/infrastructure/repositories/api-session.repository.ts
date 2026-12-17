import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';
import { SessionRepository } from '../../domain/repositories/session.repository';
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
} from '../../domain/models/session.model';
import { ApiClient } from '../api/api-client.service';
import { environment } from '@env/environment';

@Injectable({ providedIn: 'root' })
export class ApiSessionRepository extends SessionRepository {
  private readonly api = inject(ApiClient);

  private mapSessionToDomain(s: any): MentorshipSession {
    const rawDate = s.session_date || s.start_time || '';
    const dateStr = typeof rawDate === 'string' && rawDate.includes('T') ? rawDate.split('T')[0] : (typeof rawDate === 'string' && rawDate.length === 10 ? rawDate : '');

    let timeStr = '';
    if (s.start_time) {
      if (typeof s.start_time === 'string' && s.start_time.includes('T')) {
        const d = new Date(s.start_time);
        if (!isNaN(d.getTime())) {
          timeStr = d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
        }
      } else if (typeof s.start_time === 'string' && s.start_time.includes(':')) {
        const parts = s.start_time.split(':');
        const hour = parseInt(parts[0], 10);
        const min = parts[1] || '00';
        if (!isNaN(hour)) {
          const ampm = hour >= 12 ? 'PM' : 'AM';
          const h12 = hour % 12 || 12;
          timeStr = `${h12}:${min} ${ampm}`;
        }
      }
    }

    let duration = s.duration_minutes || 0;
    if (!duration && s.start_time && s.end_time && typeof s.start_time === 'string' && typeof s.end_time === 'string') {
      const sParts = s.start_time.split(':');
      const eParts = s.end_time.split(':');
      if (sParts.length >= 2 && eParts.length >= 2) {
        const startMins = parseInt(sParts[0], 10) * 60 + parseInt(sParts[1], 10);
        const endMins = parseInt(eParts[0], 10) * 60 + parseInt(eParts[1], 10);
        if (endMins > startMins) {
          duration = endMins - startMins;
        }
      }
    }
    if (!duration) duration = 45;

    const mentorName = s.mentor_name || 'Mentor';
    const mentorAvatar = s.mentor_avatar || '/images/avatars/default.svg';

    const mentorTitle = s.mentor_title || s.experience_level || 'Mentor';

    return {
      id: s.id || '',
      mentorId: s.mentor_id || '',
      mentorName: mentorName,
      mentorAvatar: mentorAvatar,
      mentorTitle: mentorTitle,
      menteeId: s.mentee_id || '',
      menteeName: s.mentee_name || 'Mentee',
      menteeAvatar: s.mentee_avatar || '',
      menteeTitle: s.mentee_title || 'Platform Engineer',
      menteeCompany: s.mentee_company || 'Platform Mentee',
      menteeBio: s.mentee_bio || '',
      menteeEmail: s.mentee_email || '',
      scheduledAt: s.start_time || s.session_date || '',
      date: dateStr,
      time: timeStr || '2:00 PM',
      timezone: s.timezone || 'UTC',
      durationMinutes: duration,
      status: (s.status as SessionStatus) || (s.booking_status === 'pending_approval' ? 'pending' : 'scheduled'),
      bookingStatus: s.booking_status || s.bookingStatus || 'pending_approval',
      topic: s.topic || 'Mentorship Strategy Session',
      notes: s.notes || '',
      roomUrl: s.meeting_link || `${environment.proleadMeetUrl || 'http://localhost:45731'}/room/pm-${s.id || 'room'}`,
      meetingLink: s.meeting_link || s.meetingLink || '',
      recordingUrl: s.recording_url || '',
      price: (s.price_cents !== undefined && s.price_cents !== null ? s.price_cents / 100 : s.price) || 0,
      priceCents: s.price_cents ?? (s.price ? Math.round(s.price * 100) : 0),
      currency: s.currency || 'USD',
      createdAt: s.created_at || ''
    };
  }

  getSessions(userId?: string, role?: string): Observable<MentorshipSession[]> {
    const params: Record<string, string> = { role: role || 'all' };
    return this.api.get<any[]>('/sessions/my', { params }).pipe(
      map(res => (Array.isArray(res) ? res : []).map(s => this.mapSessionToDomain(s)))
    );
  }

  getSessionById(id: string): Observable<MentorshipSession | null> {
    return this.api.get<any>(`/sessions/${id}`).pipe(
      map(s => s ? this.mapSessionToDomain(s) : null)
    );
  }

  bookSession(request: BookSessionRequest): Observable<MentorshipSession> {
    const scheduledDate = new Date(request.scheduledAt);
    const dateStr = scheduledDate.toISOString().split('T')[0];
    const durationMins = request.durationMinutes || 60;
    const endDate = new Date(scheduledDate.getTime() + durationMins * 60000);

    const formatTime = (d: Date) => {
      const hh = String(d.getUTCHours()).padStart(2, '0');
      const mm = String(d.getUTCMinutes()).padStart(2, '0');
      const ss = String(d.getUTCSeconds()).padStart(2, '0');
      return `${hh}:${mm}:${ss}`;
    };

    const body: any = {
      mentor_id: request.mentorId,
      session_date: dateStr,
      start_time: formatTime(scheduledDate),
      end_time: formatTime(endDate),
      timezone: request.timezone || 'UTC',
      use_package_credit: !!request.usePackageCredit,
      topic: request.topic || 'Mentorship Strategy Session',
      notes: request.notes || ''
    };

    return this.api.post<any>('/sessions', body).pipe(
      map(res => this.mapSessionToDomain(res))
    );
  }

  bookRecurringSeries(request: BookRecurringRequest): Observable<MentorshipSession[]> {
    return this.api.post<any[]>('/sessions/recurring', request).pipe(
      map(list => (Array.isArray(list) ? list : []).map(s => this.mapSessionToDomain(s)))
    );
  }

  updateSessionStatus(sessionId: string, status: SessionStatus): Observable<MentorshipSession> {
    return this.api.patch<any>(`/sessions/${sessionId}/status`, { status }).pipe(
      map(res => this.mapSessionToDomain(res))
    );
  }

  rescheduleSession(sessionId: string, newDate: string): Observable<MentorshipSession> {
    return this.api.post<any>(`/sessions/${sessionId}/reschedule`, { new_date: newDate }).pipe(
      map(res => this.mapSessionToDomain(res))
    );
  }

  getCalendarICS(sessionId: string): Observable<string> {
    return this.api.get<string>(`/sessions/${sessionId}/calendar.ics`);
  }

  joinGroupSession(sessionId: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/sessions/${sessionId}/join`, {});
  }

  getParticipants(sessionId: string): Observable<{ id: string; name: string; avatarUrl: string }[]> {
    return this.api.get<any[]>(`/sessions/${sessionId}/participants`);
  }

  processPayment(sessionId: string, paymentMethodId: string): Observable<any> {
    return this.api.post<any>(`/sessions/${sessionId}/pay`, { paymentMethodId });
  }

  completeSession(sessionId: string, rating?: number, reviewText?: string): Observable<MentorshipSession> {
    return this.api.post<any>(`/sessions/${sessionId}/complete`, { rating, reviewText }).pipe(
      map(res => this.mapSessionToDomain(res))
    );
  }

  updateSessionNotes(sessionId: string, notes: string): Observable<MentorshipSession> {
    return this.api.put<any>(`/sessions/${sessionId}/notes`, { notes }).pipe(
      map(res => this.mapSessionToDomain(res))
    );
  }

  // Agenda & Collaborative Workspace
  getAgenda(sessionId: string): Observable<SessionAgenda> {
    return this.api.get<any>(`/sessions/${sessionId}/agenda`).pipe(
      map(res => ({
        sessionId,
        items: (res?.items || []).map((it: any) => ({
          id: it.id,
          title: it.title,
          durationMinutes: it.duration_mins || it.durationMinutes || 15,
          completed: it.is_completed ?? it.completed ?? false,
          notes: it.notes
        }))
      }))
    );
  }

  saveAgenda(sessionId: string, items: SessionAgendaItem[]): Observable<SessionAgenda> {
    const payload = {
      title: 'Session Agenda',
      items: items.map(it => ({
        title: it.title,
        duration_mins: it.durationMinutes || 10,
        notes: it.notes || ''
      }))
    };
    return this.api.post<any>(`/sessions/${sessionId}/agenda`, payload).pipe(
      map(res => ({
        sessionId,
        items: (res?.items || []).map((it: any) => ({
          id: it.id,
          title: it.title,
          durationMinutes: it.duration_mins || it.durationMinutes || 10,
          completed: it.is_completed ?? it.completed ?? false,
          notes: it.notes
        }))
      }))
    );
  }

  completeAgendaItem(sessionId: string, itemId: string, completed: boolean): Observable<SessionAgendaItem> {
    return this.api.patch<any>(`/sessions/${sessionId}/agenda/items/${itemId}`, { completed }).pipe(
      map(res => ({
        id: itemId,
        title: res?.title || 'Agenda Item',
        durationMinutes: res?.duration_mins || 15,
        completed
      }))
    );
  }

  getWorkspace(sessionId: string): Observable<SessionWorkspace> {
    return this.api.get<any>(`/sessions/${sessionId}/workspace`).pipe(
      map(res => ({
        sessionId,
        content: res?.source_code ?? res?.content ?? '// Collaborative scratchpad\nconsole.log("Ready");',
        language: res?.code_language ?? res?.language ?? 'typescript',
        updatedAt: res?.updated_at || new Date().toISOString()
      }))
    );
  }

  saveWorkspace(sessionId: string, content: string, language: string): Observable<SessionWorkspace> {
    return this.api.put<any>(`/sessions/${sessionId}/workspace`, {
      source_code: content,
      code_language: language
    }).pipe(
      map(res => ({
        sessionId,
        content,
        language,
        updatedAt: res?.updated_at || new Date().toISOString()
      }))
    );
  }

  executeCode(sessionId: string, request: WorkspaceRunRequest): Observable<WorkspaceRunResult> {
    return this.api.post<WorkspaceRunResult>(`/sessions/${sessionId}/workspace/run`, request);
  }

  // Prework, Goals, Notes & Vector Insights
  getPrework(sessionId: string): Observable<SessionPrework> {
    return this.api.get<SessionPrework>(`/sessions/${sessionId}/prework`);
  }

  savePrework(sessionId: string, prework: SessionPrework): Observable<SessionPrework> {
    return this.api.post<SessionPrework>(`/sessions/${sessionId}/prework`, prework);
  }

  getGoals(sessionId: string): Observable<SessionGoal[]> {
    return this.api.get<SessionGoal[]>(`/sessions/${sessionId}/goals`);
  }

  setGoals(sessionId: string, goals: SessionGoal[]): Observable<SessionGoal[]> {
    return this.api.post<SessionGoal[]>(`/sessions/${sessionId}/goals`, { goals });
  }

  scoreGoal(sessionId: string, goalId: string, score: number, feedback?: string): Observable<SessionGoal> {
    return this.api.post<SessionGoal>(`/sessions/${sessionId}/goals/${goalId}/score`, { score, feedback });
  }

  getNotes(sessionId: string): Observable<SessionNote[]> {
    return this.api.get<any[]>(`/sessions/${sessionId}/notes`).pipe(
      map(list => (Array.isArray(list) ? list : []).map(n => ({
        id: n.id,
        sessionId: n.session_id || sessionId,
        content: n.content,
        authorId: n.author_id,
        isPrivate: false,
        createdAt: n.created_at
      })))
    );
  }

  saveNote(sessionId: string, content: string, isPrivate: boolean): Observable<SessionNote> {
    return this.api.post<any>(`/sessions/${sessionId}/notes`, { content }).pipe(
      map(n => ({
        id: n?.id || 'note_' + Date.now(),
        sessionId,
        content,
        authorId: n?.author_id || '',
        isPrivate,
        createdAt: n?.created_at || new Date().toISOString()
      }))
    );
  }

  searchNotes(query: string): Observable<SessionNote[]> {
    return this.api.get<SessionNote[]>('/sessions/notes/search', { params: { q: query } });
  }

  getKeyMoments(sessionId: string): Observable<KeyMoment[]> {
    return this.api.get<KeyMoment[]>(`/sessions/${sessionId}/moments`);
  }

  getQuickFeedback(sessionId: string): Observable<QuickFeedback> {
    return this.api.get<QuickFeedback>(`/sessions/${sessionId}/feedback`);
  }

  submitQuickFeedback(sessionId: string, feedback: QuickFeedback): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/sessions/${sessionId}/feedback`, feedback);
  }

  getRecordingConsent(sessionId: string): Observable<{ consented: boolean }> {
    return this.api.get<{ consented: boolean }>(`/sessions/${sessionId}/recording-consent`);
  }

  setRecordingConsent(sessionId: string, consented: boolean): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/sessions/${sessionId}/recording-consent`, { consented });
  }

  getAvailability(mentorId?: string): Observable<MentorAvailabilitySlot[]> {
    const url = mentorId ? `/sessions/availability?mentor_id=${mentorId}` : '/mentor/availability';
    return this.api.get<any>(url).pipe(
      map(res => {
        if (Array.isArray(res?.schedule)) {
          const tz = res?.settings?.timezone || 'UTC';
          const out: MentorAvailabilitySlot[] = [];
          for (const day of res.schedule) {
            if (day?.active && Array.isArray(day.slots)) {
              for (const sl of day.slots) {
                out.push({
                  dayOfWeek: Number(day.day_of_week),
                  startTime: sl.start_time || sl.startTime || '09:00',
                  endTime: sl.end_time || sl.endTime || '17:00',
                  timezone: tz
                });
              }
            }
          }
          return out;
        }
        const list = Array.isArray(res)
          ? res
          : (Array.isArray(res?.data)
            ? res.data
            : (Array.isArray(res?.availabilities)
              ? res.availabilities
              : (Array.isArray(res?.slots) ? res.slots : [])));
        return list
          .filter((s: any) => s && (s.day_of_week !== undefined || s.dayOfWeek !== undefined))
          .map((s: any) => ({
            dayOfWeek: Number(s.day_of_week !== undefined ? s.day_of_week : s.dayOfWeek),
            startTime: s.start_time || s.startTime || '09:00',
            endTime: s.end_time || s.endTime || '17:00',
            timezone: s.timezone || 'UTC'
          }));
      })
    );
  }

  setAvailability(slots: MentorAvailabilitySlot[]): Observable<MentorAvailabilitySlot[]> {
    return this.api.put<MentorAvailabilitySlot[]>('/mentor/availability', { slots });
  }

  getFullAvailability(mentorId?: string): Observable<any> {
    const url = mentorId ? `/sessions/availability?mentor_id=${mentorId}&full=true` : '/mentor/availability?full=true';
    return this.api.get<any>(url);
  }

  saveWeeklyAvailability(req: any): Observable<any> {
    return this.api.post<any>('/mentor/availability/weekly', req);
  }

  getAvailabilityOverrides(mentorId?: string): Observable<any[]> {
    const url = mentorId ? `/sessions/availability/overrides?mentor_id=${mentorId}` : '/mentor/availability/overrides';
    return this.api.get<any[]>(url);
  }

  addAvailabilityOverride(override: any): Observable<any> {
    return this.api.post<any>('/mentor/availability/overrides', override);
  }

  deleteAvailabilityOverride(id: string): Observable<any> {
    return this.api.delete<any>(`/mentor/availability/overrides/${id}`);
  }

  getCancellationPolicy(mentorId: string): Observable<CancellationPolicy> {
    return this.api.get<CancellationPolicy>(`/sessions/mentors/${mentorId}/cancellation-policy`);
  }

  setCancellationPolicy(policy: CancellationPolicy): Observable<CancellationPolicy> {
    return this.api.put<CancellationPolicy>('/mentor/cancellation-policy', policy);
  }

  getCoMentorSplit(sessionId: string): Observable<CoMentorSplit> {
    return this.api.get<CoMentorSplit>(`/sessions/${sessionId}/co-mentors`);
  }

  setCoMentorSplit(sessionId: string, split: CoMentorSplit): Observable<CoMentorSplit> {
    return this.api.put<CoMentorSplit>(`/sessions/${sessionId}/co-mentors`, split);
  }

  getCalendarSyncSettings(): Observable<any> {
    return this.api.get<any>('/sessions/calendar/sync');
  }

  updateCalendarSyncSettings(settings: any): Observable<any> {
    return this.api.put<any>('/sessions/calendar/sync', settings);
  }

  createGroupSession(payload: CreateGroupSessionPayload): Observable<GroupSessionItem> {
    return this.api.post<GroupSessionItem>('/sessions/group', payload);
  }

  listGroupSessions(mentorId?: string): Observable<GroupSessionItem[]> {
    const qs = mentorId ? `?mentor_id=${encodeURIComponent(mentorId)}` : '';
    return this.api.get<any>(`/sessions/group${qs}`).pipe(
      map(res => (Array.isArray(res) ? res : (Array.isArray(res?.data) ? res.data : [])))
    );
  }

  leaveGroupSession(sessionId: string): Observable<{ message: string }> {
    return this.api.delete<{ message: string }>(`/sessions/${sessionId}/join`);
  }

  getSessionParticipants(sessionId: string): Observable<SessionParticipantItem[]> {
    return this.api.get<any>(`/sessions/${sessionId}/participants`).pipe(
      map(res => (Array.isArray(res) ? res : (Array.isArray(res?.data) ? res.data : [])))
    );
  }
}

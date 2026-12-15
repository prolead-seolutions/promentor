import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';
import { ProgramRepository } from '../../domain/repositories/program.repository';
import {
  CohortEnrollment,
  CohortProgram,
  CreateProgramPayload,
  ProgramEnrollmentWithUser,
  VerifiedCertificate
} from '../../domain/models/program.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiProgramRepository extends ProgramRepository {
  private readonly api = inject(ApiClient);

  listPrograms(params?: { type?: string; mentorId?: string }): Observable<CohortProgram[]> {
    const query: string[] = [];
    if (params?.type) query.push(`type=${encodeURIComponent(params.type)}`);
    if (params?.mentorId) query.push(`mentor_id=${encodeURIComponent(params.mentorId)}`);
    const qs = query.length > 0 ? `?${query.join('&')}` : '';
    return this.api.get<any>(`/cohorts${qs}`).pipe(
      map(res => (Array.isArray(res) ? res : (Array.isArray(res?.data) ? res.data : [])))
    );
  }

  listMyPrograms(): Observable<CohortProgram[]> {
    return this.api.get<any>('/cohorts/mine').pipe(
      map(res => (Array.isArray(res) ? res : (Array.isArray(res?.data) ? res.data : [])))
    );
  }

  createProgram(payload: CreateProgramPayload): Observable<CohortProgram> {
    return this.api.post<CohortProgram>('/cohorts', payload);
  }

  deleteProgram(id: string): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>(`/cohorts/${id}`);
  }

  enrollInProgram(id: string): Observable<CohortEnrollment> {
    return this.api.post<CohortEnrollment>(`/cohorts/${id}/enroll`, {});
  }

  getMyEnrollments(): Observable<CohortEnrollment[]> {
    return this.api.get<any>('/cohorts/enrollments/me').pipe(
      map(res => (Array.isArray(res) ? res : (Array.isArray(res?.data) ? res.data : [])))
    );
  }

  completeProgram(id: string): Observable<{ success: boolean; completed: boolean; pending_approval?: boolean; certificate?: VerifiedCertificate }> {
    return this.api.post<{ success: boolean; completed: boolean; pending_approval?: boolean; certificate?: VerifiedCertificate }>(`/cohorts/${id}/complete`, {});
  }

  listProgramEnrollments(id: string): Observable<ProgramEnrollmentWithUser[]> {
    return this.api.get<any>(`/cohorts/${id}/enrollments`).pipe(
      map(res => (Array.isArray(res) ? res : (Array.isArray(res?.data) ? res.data : [])))
    );
  }

  approveProgramCompletion(id: string, userId: string): Observable<{ success: boolean; completed: boolean; certificate?: VerifiedCertificate }> {
    return this.api.post<{ success: boolean; completed: boolean; certificate?: VerifiedCertificate }>(`/cohorts/${id}/enrollments/${userId}/approve`, {});
  }

  getMyCertificates(): Observable<VerifiedCertificate[]> {
    return this.api.get<any>('/certificates/me').pipe(
      map(res => (Array.isArray(res) ? res : (Array.isArray(res?.data) ? res.data : [])))
    );
  }
}

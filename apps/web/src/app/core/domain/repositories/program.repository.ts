import { Observable } from 'rxjs';
import {
  CohortEnrollment,
  CohortProgram,
  CreateProgramPayload,
  ProgramEnrollmentWithUser,
  VerifiedCertificate
} from '../models/program.model';

export abstract class ProgramRepository {
  abstract listPrograms(params?: { type?: string; mentorId?: string }): Observable<CohortProgram[]>;
  abstract listMyPrograms(): Observable<CohortProgram[]>;
  abstract createProgram(payload: CreateProgramPayload): Observable<CohortProgram>;
  abstract deleteProgram(id: string): Observable<{ success: boolean }>;
  abstract enrollInProgram(id: string): Observable<CohortEnrollment>;
  abstract getMyEnrollments(): Observable<CohortEnrollment[]>;
  abstract completeProgram(id: string): Observable<{ success: boolean; completed: boolean; pending_approval?: boolean; certificate?: VerifiedCertificate }>;
  abstract listProgramEnrollments(id: string): Observable<ProgramEnrollmentWithUser[]>;
  abstract approveProgramCompletion(id: string, userId: string): Observable<{ success: boolean; completed: boolean; certificate?: VerifiedCertificate }>;
  abstract getMyCertificates(): Observable<VerifiedCertificate[]>;
}

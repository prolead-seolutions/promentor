import { Observable } from 'rxjs';
import { IDVerificationStatus, Dispute, IncidentReport } from '../models/trust.model';

export abstract class TrustRepository {
  abstract submitIDVerification(documentFile: File): Observable<{ success: boolean; verificationId: string }>;
  abstract getIDVerificationStatus(): Observable<IDVerificationStatus>;
  abstract openDispute(dispute: Partial<Dispute>): Observable<Dispute>;
  abstract getDispute(id: string): Observable<Dispute>;
  abstract resolveDispute(id: string, resolution: any): Observable<Dispute>;
  abstract createReport(report: Partial<IncidentReport>): Observable<IncidentReport>;
  abstract getAdminReports(): Observable<IncidentReport[]>;
}

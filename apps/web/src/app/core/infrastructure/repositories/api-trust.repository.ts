import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { TrustRepository } from '../../domain/repositories/trust.repository';
import { IDVerificationStatus, Dispute, IncidentReport } from '../../domain/models/trust.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiTrustRepository extends TrustRepository {
  private readonly api = inject(ApiClient);

  submitIDVerification(documentFile: File): Observable<{ success: boolean; verificationId: string }> {
    const formData = new FormData();
    formData.append('document', documentFile);
    return this.api.post<{ success: boolean; verificationId: string }>('/identity/verify', formData);
  }

  getIDVerificationStatus(): Observable<IDVerificationStatus> {
    return this.api.get<IDVerificationStatus>('/identity/status');
  }

  openDispute(dispute: Partial<Dispute>): Observable<Dispute> {
    return this.api.post<Dispute>('/disputes', dispute);
  }

  getDispute(id: string): Observable<Dispute> {
    return this.api.get<Dispute>(`/disputes/${id}`);
  }

  resolveDispute(id: string, resolution: any): Observable<Dispute> {
    return this.api.patch<Dispute>(`/disputes/${id}`, resolution);
  }

  createReport(report: Partial<IncidentReport>): Observable<IncidentReport> {
    return this.api.post<IncidentReport>('/reports', report);
  }

  getAdminReports(): Observable<IncidentReport[]> {
    return this.api.get<IncidentReport[]>('/admin/reports');
  }
}

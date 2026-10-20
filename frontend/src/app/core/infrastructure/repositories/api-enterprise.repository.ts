import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { EnterpriseRepository } from '../../domain/repositories/enterprise.repository';
import {
  Organisation,
  OrgMember,
  EnterpriseSkillMatrix,
  LearningPath,
  LearningPathProgress,
  SCIMUser
} from '../../domain/models/enterprise.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiEnterpriseRepository extends EnterpriseRepository {
  private readonly api = inject(ApiClient);

  createOrganisation(org: Partial<Organisation>): Observable<Organisation> {
    return this.api.post<Organisation>('/organisations', org);
  }

  getOrganisation(id: string): Observable<Organisation> {
    return this.api.get<Organisation>(`/organisations/${id}`);
  }

  addMember(orgId: string, member: Partial<OrgMember>): Observable<OrgMember> {
    return this.api.post<OrgMember>(`/organisations/${orgId}/members`, member);
  }

  getMembers(orgId: string): Observable<OrgMember[]> {
    return this.api.get<OrgMember[]>(`/organisations/${orgId}/members`);
  }

  getDashboard(orgId: string): Observable<any> {
    return this.api.get<any>(`/organisations/${orgId}/dashboard`);
  }

  allocateStipend(orgId: string, memberId: string, amountCents: number): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/organisations/${orgId}/stipends`, { memberId, amountCents });
  }

  getOrgStipends(orgId: string): Observable<any[]> {
    return this.api.get<any[]>(`/organisations/${orgId}/stipends`);
  }

  getOrgSkillMatrix(orgId: string): Observable<EnterpriseSkillMatrix> {
    return this.api.get<EnterpriseSkillMatrix>(`/organisations/${orgId}/skill-matrix`);
  }

  createLearningPath(path: Partial<LearningPath>): Observable<LearningPath> {
    return this.api.post<LearningPath>('/learning-paths', path);
  }

  getLearningPath(id: string): Observable<LearningPath> {
    return this.api.get<LearningPath>(`/learning-paths/${id}`);
  }

  enrolLearningPath(pathId: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/learning-paths/${pathId}/enrol`, {});
  }

  getLearningPathProgress(pathId: string): Observable<LearningPathProgress> {
    return this.api.get<LearningPathProgress>(`/learning-paths/${pathId}/progress`);
  }

  listSCIMUsers(): Observable<SCIMUser[]> {
    return this.api.get<SCIMUser[]>('/scim/v2/Users');
  }

  createSCIMUser(user: any): Observable<SCIMUser> {
    return this.api.post<SCIMUser>('/scim/v2/Users', user);
  }

  getSCIMUser(id: string): Observable<SCIMUser> {
    return this.api.get<SCIMUser>(`/scim/v2/Users/${id}`);
  }

  deleteSCIMUser(id: string): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>(`/scim/v2/Users/${id}`);
  }
}

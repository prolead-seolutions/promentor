import { Observable } from 'rxjs';
import {
  Organisation,
  OrgMember,
  EnterpriseSkillMatrix,
  LearningPath,
  LearningPathProgress,
  SCIMUser
} from '../models/enterprise.model';

export abstract class EnterpriseRepository {
  abstract createOrganisation(org: Partial<Organisation>): Observable<Organisation>;
  abstract getOrganisation(id: string): Observable<Organisation>;
  abstract addMember(orgId: string, member: Partial<OrgMember>): Observable<OrgMember>;
  abstract getMembers(orgId: string): Observable<OrgMember[]>;
  abstract getDashboard(orgId: string): Observable<any>;
  abstract allocateStipend(orgId: string, memberId: string, amountCents: number): Observable<{ success: boolean }>;
  abstract getOrgStipends(orgId: string): Observable<any[]>;
  abstract getOrgSkillMatrix(orgId: string): Observable<EnterpriseSkillMatrix>;

  // Learning Paths
  abstract createLearningPath(path: Partial<LearningPath>): Observable<LearningPath>;
  abstract getLearningPath(id: string): Observable<LearningPath>;
  abstract enrolLearningPath(pathId: string): Observable<{ success: boolean }>;
  abstract getLearningPathProgress(pathId: string): Observable<LearningPathProgress>;

  // SCIM 2.0
  abstract listSCIMUsers(): Observable<SCIMUser[]>;
  abstract createSCIMUser(user: any): Observable<SCIMUser>;
  abstract getSCIMUser(id: string): Observable<SCIMUser>;
  abstract deleteSCIMUser(id: string): Observable<{ success: boolean }>;
}

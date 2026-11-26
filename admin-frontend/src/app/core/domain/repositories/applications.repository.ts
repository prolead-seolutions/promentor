import { Observable } from 'rxjs';
import { MentorApplication } from '../models';

export abstract class ApplicationsRepository {
  abstract getMentorApplications(status?: string): Observable<MentorApplication[]>;
  abstract reviewMentorApplication(id: string, action: 'approved' | 'rejected', reviewNote?: string): Observable<{ message: string }>;
}

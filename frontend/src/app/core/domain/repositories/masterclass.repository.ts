import { Observable } from 'rxjs';
import { Masterclass } from '../models/masterclass.model';

export abstract class MasterclassRepository {
  abstract getMasterclasses(): Observable<Masterclass[]>;
  abstract getMasterclassById(id: string): Observable<Masterclass | null>;
  abstract enroll(masterclassId: string): Observable<boolean>;
  abstract markLessonComplete(masterclassId: string, lessonId: string): Observable<boolean>;
}

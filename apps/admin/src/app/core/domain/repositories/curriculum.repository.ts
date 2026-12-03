import { Observable } from 'rxjs';
import { AdminMasterclass, RoadmapTemplate } from '../models';

export abstract class CurriculumRepository {
  abstract getMasterclasses(): Observable<AdminMasterclass[]>;
  abstract getDiscussions(): Observable<Array<{ id: string; title: string; author: string; repliesCount: number; isPinned: boolean; isLocked: boolean }>>;
  abstract getRoadmaps(): Observable<RoadmapTemplate[]>;
}

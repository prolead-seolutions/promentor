import { Observable } from 'rxjs';
import { Mentor, MentorFilter } from '../models/mentor.model';
import {
  MentorSearchQuery,
  MentorSearchResult,
  MentorBadge,
  MentorCalendarSlot,
  MentorRelationship,
  GuidedSearchRequest,
  SkillTree,
  StudyCircle
} from '../models/match.model';

export abstract class MentorRepository {
  abstract searchMentors(filters?: MentorFilter | MentorSearchQuery): Observable<Mentor[]>;
  abstract searchMentorsDetailed(query: MentorSearchQuery): Observable<MentorSearchResult>;
  abstract getMentorById(id: string): Observable<Mentor | null>;
  abstract getFeaturedMentors(): Observable<Mentor[]>;
  abstract getRecommendedMatches(userId?: string): Observable<Mentor[]>;

  // Calendar & Badges
  abstract getMentorCalendar(mentorId: string): Observable<MentorCalendarSlot[]>;
  abstract getMentorBadges(mentorId: string): Observable<MentorBadge[]>;
  abstract listAllBadges(): Observable<MentorBadge[]>;
  abstract awardBadge(mentorId: string, badgeId: string): Observable<{ success: boolean }>;

  // Relationship & Guided Goal Search
  abstract getRelationship(mentorId: string): Observable<MentorRelationship | null>;
  abstract guidedSearch(request: GuidedSearchRequest): Observable<Mentor[]>;

  // Favorites
  abstract getFavorites(): Observable<Mentor[]>;
  abstract addFavorite(mentorId: string): Observable<{ success: boolean }>;
  abstract removeFavorite(mentorId: string): Observable<{ success: boolean }>;

  // Skill Trees & Study Circles
  abstract listSkillTrees(): Observable<SkillTree[]>;
  abstract getSkillTree(id: string): Observable<SkillTree>;
  abstract updateSkillNodeProgress(treeId: string, nodeId: string, status: string): Observable<SkillTree>;
  abstract listStudyCircles(): Observable<StudyCircle[]>;
  abstract joinStudyCircle(circleId: string): Observable<{ success: boolean }>;
  abstract leaveStudyCircle(circleId: string): Observable<{ success: boolean }>;
}

import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { MentorRepository } from '../../domain/repositories/mentor.repository';
import { Mentor, MentorFilter } from '../../domain/models/mentor.model';

@Injectable({ providedIn: 'root' })
export class SearchMentorsUseCase {
  private readonly mentorRepo = inject(MentorRepository);

  execute(filters?: MentorFilter): Observable<Mentor[]> {
    return this.mentorRepo.searchMentors(filters);
  }
}

@Injectable({ providedIn: 'root' })
export class GetMentorProfileUseCase {
  private readonly mentorRepo = inject(MentorRepository);

  execute(id: string): Observable<Mentor | null> {
    return this.mentorRepo.getMentorById(id);
  }
}

@Injectable({ providedIn: 'root' })
export class GetRecommendedMatchesUseCase {
  private readonly mentorRepo = inject(MentorRepository);

  execute(userId?: string): Observable<Mentor[]> {
    return this.mentorRepo.getRecommendedMatches(userId);
  }
}

import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';
import { MasterclassRepository } from '../../domain/repositories/masterclass.repository';
import { Masterclass } from '../../domain/models/masterclass.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiMasterclassRepository extends MasterclassRepository {
  private readonly api = inject(ApiClient);

  private mapToDomain(c: any, idx = 0): Masterclass {
    return {
      id: c.id,
      title: c.title,
      subtitle: c.summary || c.body?.substring(0, 100),
      description: c.body,
      thumbnailUrl: c.cover_image_url || '/images/avatars/ph1.jpg',
      instructorName: c.author_name || 'Staff Mentor',
      instructorTitle: 'Staff Architect',
      instructorAvatar: c.author_avatar || '/images/avatars/default.svg',
      price: 199 + idx * 50,
      originalPrice: 299 + idx * 50,
      durationTotal: `${c.duration_minutes || 45} Mins`,
      level: 'Advanced',
      rating: 4.96,
      enrolledCount: 312,
      badge: 'Bestseller',
      whatYouWillLearn: [
        'Production systems design and architecture trade-offs',
        'Clean domain models and high-throughput reliability',
        'Real-world debugging and operational observability'
      ],
      modules: [
        {
          id: 'mod_1',
          title: 'Module 1: Core Fundamentals & Architecture',
          lessons: [
            { id: 'les_1', title: '1.1 System Design Deep Dive', duration: '20 min', completed: true },
            { id: 'les_2', title: '1.2 High-Throughput Engineering', duration: '25 min', completed: false }
          ]
        }
      ]
    };
  }

  getMasterclasses(): Observable<Masterclass[]> {
    return this.api.get<{ content?: any[] } | any[]>('/content').pipe(
      map(res => {
        const list = Array.isArray(res) ? res : (res?.content || []);
        return list.map((item, idx) => this.mapToDomain(item, idx));
      })
    );
  }

  getMasterclassById(id: string): Observable<Masterclass | null> {
    return this.api.get<any>(`/content/${id}`).pipe(
      map(c => c ? this.mapToDomain(c) : null)
    );
  }

  enroll(masterclassId: string): Observable<boolean> {
    return this.api.post<{ success: boolean }>(`/content/${masterclassId}/enroll`, {}).pipe(
      map(() => true)
    );
  }

  markLessonComplete(masterclassId: string, lessonId: string): Observable<boolean> {
    return this.api.post<{ success: boolean }>(`/content/${masterclassId}/lessons/${lessonId}/complete`, {}).pipe(
      map(() => true)
    );
  }
}

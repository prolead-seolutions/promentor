import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';
import { MasterclassRepository } from '../../domain/repositories/masterclass.repository';
import { Masterclass } from '../../domain/models/masterclass.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiMasterclassRepository extends MasterclassRepository {
  private readonly api = inject(ApiClient);

  private mapToDomain(c: any): Masterclass {
    return {
      id: c.id,
      title: c.title || '',
      subtitle: c.summary || c.body?.substring(0, 100) || '',
      description: c.body || '',
      thumbnailUrl: c.cover_image_url || '',
      instructorName: c.author_name || '',
      instructorTitle: c.author_title || '',
      instructorAvatar: c.author_avatar || '',
      price: c.price || 0,
      originalPrice: c.original_price || undefined,
      durationTotal: c.duration_minutes ? `${c.duration_minutes} Mins` : '',
      level: c.level || 'All Levels',
      rating: c.rating || 0,
      enrolledCount: c.enrolled_count || c.likes_count || 0,
      badge: c.badge || undefined,
      whatYouWillLearn: Array.isArray(c.what_you_will_learn) ? c.what_you_will_learn : [],
      modules: Array.isArray(c.modules) ? c.modules : []
    };
  }

  getMasterclasses(): Observable<Masterclass[]> {
    return this.api.get<{ content?: any[]; data?: any[] } | any[]>('/content').pipe(
      map(res => {
        const list = Array.isArray(res) ? res : (res?.content || res?.data || []);
        return list.map((item) => this.mapToDomain(item));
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

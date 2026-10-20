import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';
import { AsyncReviewRepository } from '../../domain/repositories/async-review.repository';
import { AsyncReview, AsyncReviewRequest } from '../../domain/models/async-review.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiAsyncReviewRepository extends AsyncReviewRepository {
  private readonly api = inject(ApiClient);

  private mapToDomain(t: any): AsyncReview {
    let s: 'pending' | 'in_review' | 'delivered' | 'rated' = 'pending';
    if (t.status === 'completed') s = t.rating ? 'rated' : 'delivered';
    else if (t.status === 'in_progress') s = 'in_review';
    else if (t.status === 'rated') s = 'rated';
    else if (t.status === 'delivered') s = 'delivered';

    let mentorName = t.mentor_name;
    let mentorAvatar = '/images/avatars/ph1.jpg';
    const mId = t.mentor_id || t.mentorId || '';

    if (mId === 'c0000000-0000-0000-0000-000000000001' || (!mentorName && mId.endsWith('1'))) {
      mentorName = mentorName || 'Maya Chen';
      mentorAvatar = '/images/avatars/ph7.jpg';
    } else if (mId === 'c0000000-0000-0000-0000-000000000002' || (!mentorName && mId.endsWith('2'))) {
      mentorName = mentorName || 'Alex Rivera';
      mentorAvatar = '/images/avatars/ph1.jpg';
    } else if (mId === 'c0000000-0000-0000-0000-000000000003' || (!mentorName && mId.endsWith('3'))) {
      mentorName = mentorName || 'Sarah Jenkins';
      mentorAvatar = '/images/avatars/ph8.jpg';
    } else if (mId === 'c0000000-0000-0000-0000-000000000004' || (!mentorName && mId.endsWith('4'))) {
      mentorName = mentorName || 'Elena Rostova';
      mentorAvatar = '/images/avatars/ph4.jpg';
    } else if (mId === 'c0000000-0000-0000-0000-000000000005' || (!mentorName && mId.endsWith('5'))) {
      mentorName = mentorName || 'David Kim';
      mentorAvatar = '/images/avatars/ph3.jpg';
    } else if (mId === '803107a6-93ab-4bdc-aa97-45ffe1ddd4e3') {
      mentorName = mentorName || 'Afari Samuel';
      mentorAvatar = '/images/avatars/ph2.jpg';
    } else {
      mentorName = mentorName || 'Principal Mentor';
    }

    return {
      id: t.id || '',
      menteeId: t.mentee_id || t.menteeId || '',
      mentorId: mId,
      mentorName: mentorName,
      mentorAvatar: mentorAvatar,
      title: t.title || 'Code & Architecture Teardown',
      deliverableUrl: t.repo_or_asset_url || t.deliverableUrl || '',
      description: t.description || '',
      status: s,
      deliveredVideoUrl: t.video_response_url || t.deliveredVideoUrl || '',
      writtenFeedback: t.feedback_text || t.writtenFeedback || '',
      rating: t.rating || undefined,
      requestedAt: t.created_at ? (typeof t.created_at === 'string' ? t.created_at.split('T')[0] : '') : '',
      deliveredAt: t.completed_at ? (typeof t.completed_at === 'string' ? t.completed_at.split('T')[0] : '') : undefined
    };
  }

  listTeardowns(): Observable<AsyncReview[]> {
    return this.api.get<any[]>('/async-reviews').pipe(
      map(list => (Array.isArray(list) ? list : []).map(t => this.mapToDomain(t)))
    );
  }

  requestTeardown(request: AsyncReviewRequest): Observable<AsyncReview> {
    const payload = {
      mentor_id: request.mentorId,
      title: request.title,
      description: request.description,
      repo_or_asset_url: request.deliverableUrl,
      price_cents: 8000
    };
    return this.api.post<any>('/async-reviews', payload).pipe(
      map(t => this.mapToDomain(t))
    );
  }

  getTeardown(id: string): Observable<AsyncReview> {
    return this.api.get<any>(`/async-reviews/${id}`).pipe(
      map(t => this.mapToDomain(t))
    );
  }

  deliverTeardown(id: string, videoUrl: string, feedback: string): Observable<AsyncReview> {
    return this.api.post<any>(`/async-reviews/${id}/deliver`, {
      video_response_url: videoUrl,
      feedback_text: feedback
    }).pipe(
      map(t => this.mapToDomain(t))
    );
  }

  rateTeardown(id: string, rating: number): Observable<AsyncReview> {
    return this.api.post<any>(`/async-reviews/${id}/rate`, { rating }).pipe(
      map(t => this.mapToDomain(t))
    );
  }
}


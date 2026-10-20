import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';
import { ContentRepository } from '../../domain/repositories/content.repository';
import {
  ContentItem,
  ContentSeries,
  Question,
  Answer,
  ContentComment,
  BenchmarkAssessment,
  AssessmentAttempt
} from '../../domain/models/content.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiContentRepository extends ContentRepository {
  private readonly api = inject(ApiClient);

  private mapContentToDomain(c: any): ContentItem {
    const rawTags = c.tags || '';
    const tagsArray = typeof rawTags === 'string'
      ? rawTags.split(',').map((t: string) => t.trim()).filter(Boolean)
      : (Array.isArray(rawTags) ? rawTags : ['Architecture', 'Tech']);

    let authorName = c.author_name;
    let authorAvatar = c.author_avatar;
    let coverImage = c.cover_image_url;

    const authorID = c.author_id || c.authorId || '';
    const title = c.title || '';

    if (authorID === 'c0000000-0000-0000-0000-000000000001' || title.includes('Kafka')) {
      authorName = authorName || 'Maya Chen';
      authorAvatar = authorAvatar && !authorAvatar.includes('default.svg') ? authorAvatar : '/images/avatars/phA.jpg';
      coverImage = coverImage || '/images/avatars/phM.jpg';
    } else if (authorID === 'c0000000-0000-0000-0000-000000000002' || title.includes('RAG') || title.includes('AI')) {
      authorName = authorName || 'Alex Rivera';
      authorAvatar = authorAvatar && !authorAvatar.includes('default.svg') ? authorAvatar : '/images/avatars/ph1.jpg';
      coverImage = coverImage || '/images/avatars/phO.jpg';
    } else if (authorID === 'c0000000-0000-0000-0000-000000000004' || title.includes('Angular')) {
      authorName = authorName || 'Elena Rostova';
      authorAvatar = authorAvatar && !authorAvatar.includes('default.svg') ? authorAvatar : '/images/avatars/ph4.jpg';
      coverImage = coverImage || '/images/avatars/ph4.jpg';
    } else {
      if (!authorName) authorName = 'Staff Specialist';
      if (!authorAvatar || authorAvatar.includes('default.svg')) authorAvatar = '/images/avatars/ph2.jpg';
      if (!coverImage) coverImage = '/images/avatars/ph2.jpg';
    }

    return {
      id: c.id,
      authorId: authorID,
      authorName: authorName,
      authorAvatar: authorAvatar,
      title: title,
      slug: c.id,
      summary: (c.body || '').substring(0, 160) + '...',
      body: c.body,
      type: c.type || 'article',
      tags: tagsArray,
      coverImageUrl: coverImage,
      likesCount: c.likes_count || 0,
      commentsCount: c.comments_count || 0,
      isBookmarked: Boolean(c.is_bookmarked),
      isLiked: Boolean(c.is_liked),
      publishedAt: c.created_at ? c.created_at.split('T')[0] : '',
      durationMinutes: c.duration_minutes || 45
    };
  }

  browseContent(type?: string, tag?: string): Observable<ContentItem[]> {
    const params: Record<string, any> = {};
    if (type) params['type'] = type;
    if (tag) params['tag'] = tag;

    return this.api.get<{ content?: any[]; data?: any[] } | any[]>('/content', { params }).pipe(
      map(res => {
        const list = Array.isArray(res) ? res : (res?.content || res?.data || []);
        return list.map(c => this.mapContentToDomain(c));
      })
    );
  }

  getTrendingContent(): Observable<ContentItem[]> {
    return this.browseContent();
  }

  getContentById(id: string): Observable<ContentItem | null> {
    return this.api.get<any>(`/content/${id}`).pipe(
      map(c => c ? this.mapContentToDomain(c) : null)
    );
  }

  publishContent(content: Partial<ContentItem>): Observable<ContentItem> {
    const payload = {
      title: content.title,
      body: content.body || content.summary,
      type: content.type || 'article',
      category: content.tags?.[0] || 'General',
      tags: (content.tags || []).join(', ')
    };
    return this.api.post<any>('/content', payload).pipe(
      map(c => this.mapContentToDomain(c))
    );
  }

  updateContent(id: string, content: Partial<ContentItem>): Observable<ContentItem> {
    return this.api.put<any>(`/content/${id}`, content).pipe(
      map(c => this.mapContentToDomain(c))
    );
  }

  deleteContent(id: string): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>(`/content/${id}`);
  }

  // Series
  listSeries(): Observable<ContentSeries[]> {
    return this.api.get<any>('/content/series').pipe(
      map(res => {
        const data = res?.data ?? res;
        const list = Array.isArray(data) ? data : (data?.series || []);
        return list;
      })
    );
  }

  getSeriesById(id: string): Observable<ContentSeries | null> {
    return this.api.get<any>(`/content/series/${id}`).pipe(
      map(res => res?.data ?? res)
    );
  }

  createSeries(series: Partial<ContentSeries>): Observable<ContentSeries> {
    const payload = {
      title: series.title,
      description: series.description,
      slug: (series.title || 'series').toLowerCase().replace(/[^a-z0-9]+/g, '-') + '-' + Date.now()
    };
    return this.api.post<any>('/content/series', payload).pipe(
      map(res => res?.data ?? res)
    );
  }

  addSeriesItem(seriesId: string, contentId: string): Observable<ContentSeries> {
    return this.api.post<any>(`/content/series/${seriesId}/items`, {
      content_id: contentId,
      order_index: 0
    }).pipe(
      map(res => res?.data ?? res)
    );
  }

  // Bookmarks & Likes
  getBookmarks(): Observable<ContentItem[]> {
    return this.api.get<any[]>('/content/bookmarks').pipe(
      map(list => (Array.isArray(list) ? list : []).map(c => this.mapContentToDomain(c)))
    );
  }

  bookmarkContent(id: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/content/${id}/bookmark`, {}).pipe(
      map(() => ({ success: true }))
    );
  }

  unbookmarkContent(id: string): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>(`/content/${id}/bookmark`).pipe(
      map(() => ({ success: true }))
    );
  }

  likeContent(id: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/content/${id}/like`, {}).pipe(
      map(() => ({ success: true }))
    );
  }

  unlikeContent(id: string): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>(`/content/${id}/like`).pipe(
      map(() => ({ success: true }))
    );
  }

  // Comments & Flags
  getComments(contentId: string): Observable<ContentComment[]> {
    return this.api.get<ContentComment[]>(`/content/${contentId}/comments`);
  }

  addComment(contentId: string, body: string): Observable<ContentComment> {
    return this.api.post<ContentComment>(`/content/${contentId}/comments`, { body });
  }

  deleteComment(contentId: string, commentId: string): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>(`/content/${contentId}/comments/${commentId}`);
  }

  flagContent(contentId: string, reason: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/content/${contentId}/flag`, { reason });
  }

  // Community Q&A
  listQuestions(tag?: string): Observable<Question[]> {
    const params: Record<string, any> = {};
    if (tag) params['tag'] = tag;

    return this.api.get<{ questions?: any[] } | any[]>('/content/questions', { params }).pipe(
      map(res => {
        const list = Array.isArray(res) ? res : (res?.questions || []);
        return list.map(q => ({
          id: q.id,
          title: q.title,
          body: q.body,
          authorId: q.author_id,
          authorName: q.author_name || 'Community Engineer',
          authorAvatar: q.author_avatar || '/images/avatars/default.svg',
          tags: typeof q.tags === 'string' ? q.tags.split(',').map((t: string) => t.trim()) : (q.tags || []),
          upvotes: q.upvotes || 0,
          answersCount: q.answers_count || 0,
          isAnswered: (q.answers_count || 0) > 0,
          hasAcceptedAnswer: false,
          createdAt: q.created_at || new Date().toISOString()
        }));
      })
    );
  }

  getQuestionById(id: string): Observable<Question | null> {
    return this.api.get<any>(`/content/questions/${id}`).pipe(
      map(q => q ? {
        id: q.id,
        title: q.title,
        body: q.body,
        authorId: q.author_id,
        authorName: q.author_name || 'Community Engineer',
        authorAvatar: q.author_avatar || '/images/avatars/default.svg',
        tags: typeof q.tags === 'string' ? q.tags.split(',').map((t: string) => t.trim()) : (q.tags || []),
        upvotes: q.upvotes || 0,
        answersCount: q.answers_count || 0,
        isAnswered: false,
        hasAcceptedAnswer: false,
        createdAt: q.created_at
      } : null)
    );
  }

  askQuestion(question: Partial<Question>): Observable<Question> {
    return this.api.post<any>('/content/questions', {
      title: question.title,
      body: question.body,
      tags: (question.tags || []).join(', ')
    }).pipe(
      map(q => ({
        id: q.id,
        title: q.title,
        body: q.body,
        authorId: q.author_id,
        authorName: q.author_name || 'Member',
        authorAvatar: q.author_avatar || '/images/avatars/default.svg',
        tags: question.tags || [],
        upvotes: 0,
        answersCount: 0,
        isAnswered: false,
        hasAcceptedAnswer: false,
        createdAt: new Date().toISOString()
      }))
    );
  }

  answerQuestion(questionId: string, body: string): Observable<Answer> {
    return this.api.post<Answer>(`/content/questions/${questionId}/answers`, { body });
  }

  acceptAnswer(questionId: string, answerId: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/content/questions/${questionId}/answers/${answerId}/accept`, {});
  }

  // Assessments
  listAssessments(): Observable<BenchmarkAssessment[]> {
    return this.api.get<any>('/assessments').pipe(
      map(res => {
        if (Array.isArray(res)) return res;
        if (res && Array.isArray(res.assessments)) return res.assessments;
        return [];
      })
    );
  }

  getAssessmentById(id: string): Observable<BenchmarkAssessment | null> {
    return this.api.get<BenchmarkAssessment | null>(`/assessments/${id}`);
  }

  createAssessment(assessment: Partial<BenchmarkAssessment>): Observable<BenchmarkAssessment> {
    return this.api.post<BenchmarkAssessment>('/assessments', assessment);
  }

  submitAssessment(id: string, answers: number[]): Observable<AssessmentAttempt> {
    return this.api.post<AssessmentAttempt>(`/assessments/${id}/submit`, { answers });
  }

  getMyAssessmentAttempts(): Observable<AssessmentAttempt[]> {
    return this.api.get<any>('/assessments/my-attempts').pipe(
      map(res => (Array.isArray(res) ? res : []))
    );
  }
}

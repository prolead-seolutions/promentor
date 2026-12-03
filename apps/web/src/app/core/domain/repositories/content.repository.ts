import { Observable } from 'rxjs';
import {
  ContentItem,
  ContentSeries,
  Question,
  Answer,
  ContentComment,
  BenchmarkAssessment,
  AssessmentAttempt
} from '../models/content.model';

export abstract class ContentRepository {
  // Articles, Workshops, Webinars
  abstract browseContent(type?: string, tag?: string): Observable<ContentItem[]>;
  abstract getTrendingContent(): Observable<ContentItem[]>;
  abstract getContentById(id: string): Observable<ContentItem | null>;
  abstract publishContent(content: Partial<ContentItem>): Observable<ContentItem>;
  abstract updateContent(id: string, content: Partial<ContentItem>): Observable<ContentItem>;
  abstract deleteContent(id: string): Observable<{ success: boolean }>;

  // Series
  abstract listSeries(): Observable<ContentSeries[]>;
  abstract listMySeries(): Observable<ContentSeries[]>;
  abstract getSeriesById(id: string): Observable<ContentSeries | null>;
  abstract createSeries(series: Partial<ContentSeries>): Observable<ContentSeries>;
  abstract updateSeries(id: string, series: Partial<ContentSeries>): Observable<ContentSeries>;
  abstract deleteSeries(id: string): Observable<{ success: boolean }>;
  abstract addSeriesItem(seriesId: string, contentId: string): Observable<ContentSeries>;

  // Bookmarks & Likes
  abstract getBookmarks(): Observable<ContentItem[]>;
  abstract bookmarkContent(id: string): Observable<{ success: boolean }>;
  abstract unbookmarkContent(id: string): Observable<{ success: boolean }>;
  abstract likeContent(id: string): Observable<{ success: boolean }>;
  abstract unlikeContent(id: string): Observable<{ success: boolean }>;

  // Comments & Moderation Flags
  abstract getComments(contentId: string): Observable<ContentComment[]>;
  abstract addComment(contentId: string, body: string): Observable<ContentComment>;
  abstract deleteComment(contentId: string, commentId: string): Observable<{ success: boolean }>;
  abstract flagContent(contentId: string, reason: string): Observable<{ success: boolean }>;

  // Community Q&A
  abstract listQuestions(tag?: string): Observable<Question[]>;
  abstract getQuestionById(id: string): Observable<Question | null>;
  abstract askQuestion(question: Partial<Question>): Observable<Question>;
  abstract answerQuestion(questionId: string, body: string): Observable<Answer>;
  abstract acceptAnswer(questionId: string, answerId: string): Observable<{ success: boolean }>;

  // Skill Benchmark Assessments
  abstract listAssessments(): Observable<BenchmarkAssessment[]>;
  abstract getAssessmentById(id: string): Observable<BenchmarkAssessment | null>;
  abstract createAssessment(assessment: Partial<BenchmarkAssessment>): Observable<BenchmarkAssessment>;
  abstract submitAssessment(id: string, answers: number[]): Observable<AssessmentAttempt>;
  abstract getMyAssessmentAttempts(): Observable<AssessmentAttempt[]>;
}

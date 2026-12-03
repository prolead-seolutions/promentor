import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ContentRepository } from '@core/domain/repositories/content.repository';
import { ContentItem, Question, ContentComment } from '@core/domain/models/content.model';
import { AppStore } from '@presentation/state/app.store';

export interface ForumThread {
  id: string;
  type: 'discussion' | 'question';
  title: string;
  body: string;
  category: string;
  tags: string[];
  authorId: string;
  authorName: string;
  authorAvatar?: string;
  authorRole?: string;
  likesCount: number;
  commentsCount: number;
  isLiked?: boolean;
  isBookmarked?: boolean;
  createdAt: string;
  acceptedAnswerId?: string;
  comments?: {
    id: string;
    authorName: string;
    authorRole?: string;
    authorAvatar?: string;
    body: string;
    createdAt: string;
  }[];
}

@Component({
  selector: 'app-discussions',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './discussions.component.html',
  styleUrl: './discussions.component.scss'
})
export class DiscussionsComponent implements OnInit {
  private readonly contentRepo = inject(ContentRepository);
  readonly store = inject(AppStore);

  readonly threads = signal<ForumThread[]>([]);
  readonly loading = signal<boolean>(true);
  readonly selectedCategory = signal<string>('All');
  readonly searchQuery = signal<string>('');

  // Active Thread Modal
  readonly activeThread = signal<ForumThread | null>(null);
  readonly newReplyBody = signal<string>('');
  readonly postingReply = signal<boolean>(false);

  // New Post Modal
  readonly showCreateModal = signal<boolean>(false);
  readonly newPostTitle = signal<string>('');
  readonly newPostCategory = signal<string>('System Architecture');
  readonly newPostType = signal<'discussion' | 'question'>('discussion');
  readonly newPostTags = signal<string>('Architecture, BestPractices');
  readonly newPostBody = signal<string>('');
  readonly creatingPost = signal<boolean>(false);

  readonly categories = [
    'All',
    'System Architecture',
    'Distributed Systems',
    'Artificial Intelligence',
    'Frontend Engineering',
    'Career Growth',
    'Technical Q&A'
  ];

  ngOnInit(): void {
    this.loadThreads();
  }

  loadThreads(): void {
    this.loading.set(true);

    this.contentRepo.browseContent().subscribe({
      next: (items: ContentItem[]) => {
        const mappedFromContent: ForumThread[] = (items || []).map(c => {
          const rawType = c.type as string;
          const isDiscussionType = rawType === 'discussion' || rawType === 'article' || rawType === 'guide' || rawType === 'workshop';
          return {
            id: c.id,
            type: isDiscussionType ? 'discussion' : 'question',
            title: c.title,
            body: c.body || c.summary,
            category: c.tags?.[0] || 'System Architecture',
            tags: c.tags || ['Engineering'],
            authorId: c.authorId,
            authorName: c.authorName || 'Contributor',
            authorAvatar: c.authorAvatar || '/images/avatars/default.svg',
            authorRole: 'Verified Contributor',
            likesCount: c.likesCount || 0,
            commentsCount: c.commentsCount || 0,
            isLiked: c.isLiked,
            isBookmarked: c.isBookmarked,
            createdAt: c.publishedAt || 'Recently',
            comments: []
          };
        });

        this.contentRepo.listQuestions().subscribe({
          next: (questions: Question[]) => {
            const mappedQuestions: ForumThread[] = (questions || []).map(q => ({
              id: q.id,
              type: 'question',
              title: q.title,
              body: q.body,
              category: 'Technical Q&A',
              tags: q.tags || ['Q&A'],
              authorId: q.authorId,
              authorName: q.authorName || 'Mentee',
              authorAvatar: q.authorAvatar || '/images/avatars/default.svg',
              authorRole: 'Mentee',
              likesCount: 0,
              commentsCount: q.answersCount || 0,
              createdAt: q.createdAt || 'Recently',
              comments: []
            }));

            this.threads.set([...mappedQuestions, ...mappedFromContent]);
            this.loading.set(false);
          },
          error: () => {
            this.threads.set(mappedFromContent);
            this.loading.set(false);
          }
        });
      },
      error: () => {
        this.loading.set(false);
      }
    });
  }

  readonly filteredThreads = computed(() => {
    let list = this.threads();
    const cat = this.selectedCategory();
    const query = this.searchQuery().trim().toLowerCase();

    if (cat !== 'All') {
      if (cat === 'Technical Q&A') {
        list = list.filter(t => t.type === 'question');
      } else {
        list = list.filter(t =>
          t.category.toLowerCase().includes(cat.toLowerCase()) ||
          t.tags.some(tag => tag.toLowerCase().includes(cat.toLowerCase()))
        );
      }
    }

    if (query) {
      list = list.filter(t =>
        t.title.toLowerCase().includes(query) ||
        t.body.toLowerCase().includes(query) ||
        t.tags.some(tag => tag.toLowerCase().includes(query)) ||
        t.authorName.toLowerCase().includes(query)
      );
    }

    return list;
  });

  openThread(thread: ForumThread): void {
    this.activeThread.set({ ...thread, comments: [] });
    this.newReplyBody.set('');

    this.contentRepo.getComments(thread.id).subscribe({
      next: (comments: ContentComment[]) => {
        const mapped = (comments || []).map((c: ContentComment) => ({
          id: c.id,
          authorName: c.authorName || 'Contributor',
          authorRole: 'Community Mentee',
          authorAvatar: c.authorAvatar || '/images/avatars/default.svg',
          body: c.body,
          createdAt: c.createdAt ? new Date(c.createdAt).toLocaleDateString() : 'Recently'
        }));
        this.activeThread.update(curr => curr ? { ...curr, comments: mapped } : null);
      },
      error: () => {}
    });
  }

  closeThread(): void {
    this.activeThread.set(null);
  }

  toggleLike(thread: ForumThread, event?: Event): void {
    if (event) event.stopPropagation();
    const isLiked = !thread.isLiked;
    thread.isLiked = isLiked;
    thread.likesCount += isLiked ? 1 : -1;

    if (isLiked) {
      this.contentRepo.likeContent(thread.id).subscribe();
    } else {
      this.contentRepo.unlikeContent(thread.id).subscribe();
    }
  }

  toggleBookmark(thread: ForumThread, event?: Event): void {
    if (event) event.stopPropagation();
    const isBookmarked = !thread.isBookmarked;
    thread.isBookmarked = isBookmarked;

    if (isBookmarked) {
      this.contentRepo.bookmarkContent(thread.id).subscribe();
    } else {
      this.contentRepo.unbookmarkContent(thread.id).subscribe();
    }
  }

  submitReply(): void {
    const body = this.newReplyBody().trim();
    const current = this.activeThread();
    if (!body || !current) return;

    this.postingReply.set(true);
    const currentUser = this.store.currentUser();
    const newComment = {
      id: 'reply-' + Date.now(),
      authorName: currentUser?.name || 'You',
      authorRole: currentUser?.role === 'mentor' ? 'Verified Mentor' : 'Mentee',
      authorAvatar: currentUser?.avatarUrl || '/images/avatars/default.svg',
      body: body,
      createdAt: 'Just now'
    };

    if (!current.comments) current.comments = [];
    current.comments.push(newComment);
    current.commentsCount++;

    this.threads.update(list => list.map(t => t.id === current.id ? { ...current } : t));
    this.activeThread.set({ ...current });
    this.newReplyBody.set('');
    this.postingReply.set(false);

    this.contentRepo.addComment(current.id, body).subscribe();
  }

  openCreateModal(): void {
    this.showCreateModal.set(true);
  }

  closeCreateModal(): void {
    this.showCreateModal.set(false);
  }

  submitCreatePost(): void {
    const title = this.newPostTitle().trim();
    const body = this.newPostBody().trim();
    if (!title || !body) return;

    this.creatingPost.set(true);
    const currentUser = this.store.currentUser();
    const tags = this.newPostTags().split(',').map(t => t.trim()).filter(Boolean);

    const newThread: ForumThread = {
      id: 'thread-' + Date.now(),
      type: this.newPostType(),
      title,
      body,
      category: this.newPostCategory(),
      tags: tags.length ? tags : ['General'],
      authorId: currentUser?.id || 'me',
      authorName: currentUser?.name || 'Community Mentee',
      authorAvatar: currentUser?.avatarUrl || '/images/avatars/default.svg',
      authorRole: currentUser?.role === 'mentor' ? 'Verified Mentor' : 'Mentee',
      likesCount: 1,
      commentsCount: 0,
      createdAt: 'Just now',
      comments: []
    };

    this.threads.update(list => [newThread, ...list]);
    this.creatingPost.set(false);
    this.showCreateModal.set(false);

    this.newPostTitle.set('');
    this.newPostBody.set('');

    if (newThread.type === 'question') {
      this.contentRepo.askQuestion({
        title,
        body,
        tags
      }).subscribe();
    } else {
      this.contentRepo.publishContent({
        title,
        body,
        type: 'discussion',
        tags
      }).subscribe();
    }
  }
}

import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { ContentRepository } from '@core/domain/repositories/content.repository';
import { ContentItem } from '@core/domain/models/content.model';

export interface PlaybookCourse {
  id: string;
  title: string;
  category: string;
  duration?: string;
  instructorName?: string;
  instructorAvatar?: string;
  coverImage?: string;
  likesCount: number;
  commentsCount: number;
  description: string;
  type?: string;
  publishedAt?: string;
  isBookmarked?: boolean;
}

@Component({
  selector: 'app-learning',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './learning.component.html',
  styleUrl: './learning.component.scss'
})
export class LearningComponent implements OnInit {
  private readonly contentRepo = inject(ContentRepository);

  readonly searchQuery = signal('');
  readonly selectedCategory = signal('All topics');
  readonly bookmarkedIds = signal<Set<string>>(new Set());
  readonly selectedCourseModal = signal<PlaybookCourse | null>(null);
  readonly allCourses = signal<PlaybookCourse[]>([]);

  readonly categories = [
    'All topics',
    'Distributed Systems',
    'AI & ML',
    'Frontend',
    'Architecture'
  ];

  ngOnInit(): void {
    try {
      const saved = localStorage.getItem('pm_bookmarked_playbooks');
      if (saved) {
        this.bookmarkedIds.set(new Set(JSON.parse(saved)));
      }
    } catch {
      // Ignore
    }

    this.loadContent();
  }

  loadContent(category?: string): void {
    const tag = category && category !== 'All topics' ? category : undefined;
    this.contentRepo.browseContent(undefined, tag).subscribe({
      next: (list) => {
        if (list && list.length > 0) {
          const mapped = list.map((item) => this.mapToPlaybook(item));
          this.allCourses.set(mapped);
        } else if (!tag) {
          this.allCourses.set([]);
        }
      },
      error: () => {
        this.allCourses.set([]);
      }
    });
  }

  private mapToPlaybook(b: ContentItem): PlaybookCourse {
    const rawTag = b.tags && b.tags.length > 0 ? b.tags[0] : (b.type || 'General');

    return {
      id: b.id,
      title: b.title,
      category: rawTag,
      duration: b.durationMinutes ? `${b.durationMinutes}m` : undefined,
      instructorName: b.authorName || undefined,
      instructorAvatar: b.authorAvatar || undefined,
      coverImage: b.coverImageUrl || undefined,
      likesCount: b.likesCount || 0,
      commentsCount: b.commentsCount || 0,
      description: b.summary || b.body || '',
      type: b.type,
      publishedAt: b.publishedAt,
      isBookmarked: b.isBookmarked || this.bookmarkedIds().has(b.id)
    };
  }

  readonly filteredCourses = computed(() => {
    let list = this.allCourses();
    const cat = this.selectedCategory();
    if (cat !== 'All topics') {
      list = list.filter(c => c.category.toLowerCase().includes(cat.toLowerCase()) || cat.toLowerCase().includes(c.category.toLowerCase()));
    }

    const q = this.searchQuery().toLowerCase().trim();
    if (q) {
      list = list.filter(c =>
        c.title.toLowerCase().includes(q) ||
        (c.instructorName && c.instructorName.toLowerCase().includes(q)) ||
        c.category.toLowerCase().includes(q) ||
        c.description.toLowerCase().includes(q)
      );
    }
    return list;
  });

  setCategory(cat: string): void {
    this.selectedCategory.set(cat);
    this.loadContent(cat);
  }

  onSearch(event: Event): void {
    const target = event.target as HTMLInputElement;
    this.searchQuery.set(target.value);
  }

  clearSearch(): void {
    this.searchQuery.set('');
  }

  toggleBookmark(id: string, event: MouseEvent): void {
    event.preventDefault();
    event.stopPropagation();
    const current = new Set(this.bookmarkedIds());
    const isSaved = current.has(id);
    if (isSaved) {
      current.delete(id);
      this.contentRepo.unbookmarkContent(id).subscribe({ error: () => {} });
    } else {
      current.add(id);
      this.contentRepo.bookmarkContent(id).subscribe({ error: () => {} });
    }
    this.bookmarkedIds.set(current);
    try {
      localStorage.setItem('pm_bookmarked_playbooks', JSON.stringify(Array.from(current)));
    } catch {
      // Ignore
    }
  }

  isBookmarked(id: string): boolean {
    return this.bookmarkedIds().has(id);
  }

  openPreview(course: PlaybookCourse): void {
    this.selectedCourseModal.set(course);
  }

  closePreview(): void {
    this.selectedCourseModal.set(null);
  }

  onImgError(event: Event): void {
    const img = event.target as HTMLImageElement;
    if (img && !img.src.endsWith('/images/avatars/default.svg')) {
      img.src = '/images/avatars/default.svg';
    }
  }
}

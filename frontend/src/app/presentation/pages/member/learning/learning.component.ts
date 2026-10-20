import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { ContentRepository } from '@core/domain/repositories/content.repository';
import { ContentItem } from '@core/domain/models/content.model';


export interface PlaybookCourse {
  id: string;
  title: string;
  category: string;
  difficulty: string;
  duration: string;
  lessonsCount: number;
  instructorName: string;
  instructorTitle: string;
  instructorAvatar: string;
  coverImage: string;
  rating: number;
  studentsCount: number;
  description: string;
  syllabus: { title: string; duration: string }[];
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
          const mapped = list.map((item, idx) => this.mapToPlaybook(item, idx));
          this.allCourses.set(mapped);
        } else if (!tag) {
          this.allCourses.set([]);
        }
      },
      error: () => {}
    });
  }

  private mapToPlaybook(b: ContentItem, index: number): PlaybookCourse {
    const rawTag = b.tags && b.tags.length > 0 ? b.tags[0] : (b.type || 'Engineering');
    const titleLower = b.title.toLowerCase();

    let instructorName = b.authorName || 'Staff Specialist';
    let instructorTitle = 'Senior Executive Mentor';
    let instructorAvatar = b.authorAvatar || '/images/avatars/ph1.jpg';
    let coverImage = b.coverImageUrl || '/images/avatars/ph1.jpg';
    let category = rawTag;

    if (titleLower.includes('kafka') || titleLower.includes('streaming')) {
      instructorName = 'Maya Chen';
      instructorTitle = 'Staff Distributed Systems Architect · Ex-Netflix';
      instructorAvatar = '/images/avatars/phA.jpg';
      coverImage = '/images/avatars/phM.jpg';
      category = 'Distributed Systems';
    } else if (titleLower.includes('rag') || titleLower.includes('vector') || titleLower.includes('ai')) {
      instructorName = 'Alex Rivera';
      instructorTitle = 'Principal AI Research Engineer';
      instructorAvatar = '/images/avatars/ph1.jpg';
      coverImage = '/images/avatars/phO.jpg';
      category = 'AI & ML';
    } else if (titleLower.includes('angular') || titleLower.includes('frontend')) {
      instructorName = 'Elena Rostova';
      instructorTitle = 'Staff Frontend Architect · Angular Specialist';
      instructorAvatar = '/images/avatars/ph4.jpg';
      coverImage = '/images/avatars/ph4.jpg';
      category = 'Frontend';
    } else {
      const code = index % 10;
      coverImage = `/images/avatars/ph${code}.jpg`;
      instructorAvatar = `/images/avatars/ph${code}.jpg`;
    }

    return {
      id: b.id,
      title: b.title,
      category,
      difficulty: 'Advanced · 2h',
      duration: `${b.durationMinutes || 45}m`,
      lessonsCount: 6,
      instructorName,
      instructorTitle,
      instructorAvatar,
      coverImage,
      rating: 4.9,
      studentsCount: 320 + (b.likesCount || 0) * 2,
      description: b.summary || b.body || '',
      isBookmarked: b.isBookmarked || this.bookmarkedIds().has(b.id),
      syllabus: [
        { title: 'Core Principles & Architecture Design', duration: '15m' },
        { title: 'Production Implementation & Scaling', duration: '20m' },
        { title: 'Disaster Recovery & Failure Modes', duration: '18m' },
        { title: 'Executive Summary & Action Checklist', duration: '12m' }
      ]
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
        c.instructorName.toLowerCase().includes(q) ||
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
    img.src = '/images/avatars/ph1.jpg';
  }
}

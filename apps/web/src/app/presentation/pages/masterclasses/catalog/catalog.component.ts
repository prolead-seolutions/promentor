import { Component, inject, OnInit, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink, ActivatedRoute } from '@angular/router';
import { forkJoin, of } from 'rxjs';
import { catchError } from 'rxjs/operators';
import { ContentRepository } from '@core/domain/repositories/content.repository';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';

export interface MasterclassLesson {
  num: number;
  title: string;
  subtitle?: string;
  duration?: string;
}

export interface MasterclassItem {
  id: string;
  title: string;
  instructor?: string;
  instructorTitle?: string;
  instructorCompany?: string;
  instructorAva?: string;
  authorId?: string;
  category: string;
  rating?: number;
  reviewCount?: number;
  price?: number;
  bgClass?: string;
  description: string;
  duration?: string;
  level?: string;
  lessonsCount?: number;
  tags?: string[];
  lessons?: MasterclassLesson[];
}

@Component({
  selector: 'app-masterclass-catalog',
  standalone: true,
  imports: [CommonModule, RouterLink, FormsModule],
  templateUrl: './catalog.component.html',
  styleUrl: './catalog.component.scss'
})
export class MasterclassCatalogComponent implements OnInit {
  private readonly contentRepo = inject(ContentRepository);
  private readonly mentorRepo = inject(MentorRepository);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);

  isLoading = signal<boolean>(true);
  activeTab = signal<'browse' | 'library'>('browse');
  selectedCategory = signal<string>('All');
  searchQuery = signal<string>('');
  selectedLevel = signal<string>('All');
  sortBy = signal<'popular' | 'rating' | 'newest'>('popular');
  savedIds = signal<string[]>([]);
  selectedClassDetail = signal<MasterclassItem | null>(null);

  // Topic Request Modal state
  showRequestModal = signal<boolean>(false);
  requestTopic = signal<string>('');
  requestEmail = signal<string>('');
  requestSubmitted = signal<boolean>(false);

  classes = signal<MasterclassItem[]>([]);

  readonly defaultCategories = [
    'All',
    'Distributed Systems',
    'System Architecture',
    'Engineering Leadership',
    'AI & ML Systems',
    'Cloud & Kubernetes'
  ];

  readonly categories = computed(() => {
    const set = new Set<string>(this.defaultCategories);
    for (const c of this.classes()) {
      if (c.category) set.add(c.category);
      if (c.tags) {
        c.tags.forEach(t => {
          if (t && t.trim()) set.add(t.trim());
        });
      }
    }
    return Array.from(set);
  });

  readonly hasActiveFilters = computed(() => {
    return this.selectedCategory() !== 'All' || this.searchQuery().trim().length > 0 || this.selectedLevel() !== 'All';
  });

  readonly filteredClasses = computed(() => {
    let list = this.classes();
    const cat = this.selectedCategory();
    if (cat !== 'All') {
      list = list.filter(c =>
        c.category.toLowerCase().includes(cat.toLowerCase()) ||
        cat.toLowerCase().includes(c.category.toLowerCase()) ||
        c.tags?.some(t => t.toLowerCase().includes(cat.toLowerCase()) || cat.toLowerCase().includes(t.toLowerCase()))
      );
    }

    const query = this.searchQuery().trim().toLowerCase();
    if (query) {
      list = list.filter(c =>
        c.title.toLowerCase().includes(query) ||
        c.description.toLowerCase().includes(query) ||
        (c.instructor && c.instructor.toLowerCase().includes(query)) ||
        c.category.toLowerCase().includes(query) ||
        c.tags?.some(t => t.toLowerCase().includes(query))
      );
    }

    const level = this.selectedLevel();
    if (level !== 'All') {
      list = list.filter(c => c.level === level);
    }

    const sort = this.sortBy();
    if (sort === 'rating') {
      list = [...list].sort((a, b) => (b.rating || 0) - (a.rating || 0));
    } else if (sort === 'popular') {
      list = [...list].sort((a, b) => (b.reviewCount || 0) - (a.reviewCount || 0));
    }

    return list;
  });

  readonly savedClasses = computed(() => {
    const sIds = this.savedIds();
    return this.classes().filter(c => sIds.includes(c.id));
  });

  ngOnInit(): void {
    try {
      const saved = localStorage.getItem('pm_saved_masterclasses');
      if (saved) {
        this.savedIds.set(JSON.parse(saved));
      }
    } catch {}

    this.route.paramMap.subscribe(params => {
      const id = params.get('id');
      if (id) {
        this.openDetail(id);
      }
    });

    this.isLoading.set(true);

    forkJoin({
      content: this.contentRepo.browseContent().pipe(catchError(() => of([]))),
      mentors: this.mentorRepo.searchMentors().pipe(catchError(() => of([]))),
      series: this.contentRepo.listSeries().pipe(catchError(() => of([])))
    }).subscribe({
      next: ({ content, mentors, series }) => {
        this.isLoading.set(false);

        const mentorMap = new Map<string, any>();
        (mentors || []).forEach(m => {
          if (m.id) mentorMap.set(m.id, m);
          if ((m as any).userId) mentorMap.set((m as any).userId, m);
        });

        // 1. Map mentor-published masterclass series
        const seriesItems: MasterclassItem[] = [];
        (series || []).forEach((s, idx) => {
          if (s.title.startsWith('[Draft]')) return;

          let parsed: any = null;
          try {
            const raw = (s.description || '')
              .replace(/&#34;/g, '"')
              .replace(/&quot;/g, '"')
              .replace(/&#39;/g, "'")
              .replace(/&amp;/g, '&');
            if (raw.startsWith('{') || raw.includes('"modules"')) {
              parsed = JSON.parse(raw);
            }
          } catch {}

          const lessons: MasterclassLesson[] = [];
          (parsed?.modules || []).forEach((m: any) => {
            (m.lessons || []).forEach((l: any) => {
              lessons.push({
                num: lessons.length + 1,
                title: l.title,
                subtitle: m.title,
                duration: l.durationMinutes ? `${l.durationMinutes}m` : '15m'
              });
            });
          });

          const matchedMentor = mentorMap.get(s.authorId);
          const instName = matchedMentor ? matchedMentor.name : undefined;
          const instTitle = matchedMentor?.title || undefined;
          const instCompany = matchedMentor?.company || undefined;
          const instAva = matchedMentor?.avatarUrl || undefined;
          const rating = matchedMentor?.averageRating || matchedMentor?.rating || undefined;
          const reviewCount = matchedMentor?.reviewCount || undefined;

          const totalMins = lessons.reduce((acc, l) => acc + (parseInt(l.duration || '15') || 15), 0);

          seriesItems.push({
            id: s.id,
            title: s.title,
            instructor: instName,
            instructorTitle: instTitle,
            instructorCompany: instCompany,
            instructorAva: instAva,
            authorId: matchedMentor?.id || s.authorId,
            category: parsed?.category || 'Engineering Architecture',
            rating,
            reviewCount,
            price: parsed?.price || 129,
            bgClass: `ph${(idx % 6) + 1}`,
            description: parsed?.description || parsed?.transformation || (parsed ? s.title : s.description) || '',
            duration: totalMins ? `${totalMins}m` : '45m',
            level: parsed?.level || 'Intermediate',
            lessonsCount: lessons.length || 1,
            tags: [parsed?.category || 'System Design', 'Masterclass', 'Live Cohort'],
            lessons: lessons.length ? lessons : undefined
          });
        });

        // 2. Map existing individual content items
        const liveItems: MasterclassItem[] = (content || []).map((it, idx) => {
          const matchedMentor = mentorMap.get(it.authorId);
          const instName = matchedMentor ? matchedMentor.name : (it.authorName || undefined);
          const instTitle = matchedMentor?.title || undefined;
          const instCompany = matchedMentor?.company || undefined;
          const instAva = matchedMentor?.avatarUrl || it.authorAvatar || undefined;
          const rating = matchedMentor?.averageRating || matchedMentor?.rating || undefined;
          const reviewCount = matchedMentor?.reviewCount || undefined;

          const primaryCat = it.tags?.[0] || it.type || 'Engineering Architecture';
          const durFormatted = it.durationMinutes ? `${it.durationMinutes}m` : undefined;

          return {
            id: it.id,
            title: it.title,
            instructor: instName,
            instructorTitle: instTitle,
            instructorCompany: instCompany,
            instructorAva: instAva,
            authorId: matchedMentor?.id || it.authorId,
            category: primaryCat,
            rating,
            reviewCount,
            price: undefined,
            bgClass: `ph${((idx + seriesItems.length) % 6) + 1}`,
            description: it.summary || it.body || '',
            duration: durFormatted,
            level: undefined,
            lessonsCount: undefined,
            tags: it.tags || [],
            lessons: undefined
          };
        });

        const combined = [...seriesItems, ...liveItems];
        this.classes.set(combined);

        const id = this.route.snapshot.paramMap.get('id');
        if (id) {
          this.openDetail(id);
        }
      },
      error: () => {
        this.isLoading.set(false);
        this.classes.set([]);
      }
    });
  }

  getCategoryCount(cat: string): number {
    if (cat === 'All') return this.classes().length;
    return this.classes().filter(c =>
      c.category.toLowerCase() === cat.toLowerCase() ||
      c.tags?.some(t => t.toLowerCase() === cat.toLowerCase())
    ).length;
  }

  clearFilters(): void {
    this.selectedCategory.set('All');
    this.searchQuery.set('');
    this.selectedLevel.set('All');
  }

  isSaved(id: string): boolean {
    return this.savedIds().includes(id);
  }

  toggleSave(id: string, event: Event): void {
    event.stopPropagation();
    let updated: string[];
    if (this.isSaved(id)) {
      updated = this.savedIds().filter(i => i !== id);
    } else {
      updated = [...this.savedIds(), id];
    }
    this.savedIds.set(updated);
    try {
      localStorage.setItem('pm_saved_masterclasses', JSON.stringify(updated));
    } catch {}
  }

  openDetail(id: string): void {
    const found = this.classes().find(c => c.id === id);
    if (found) {
      this.selectedClassDetail.set(found);
      window.scrollTo({ top: 0, behavior: 'smooth' });
    }
  }

  closeDetail(): void {
    this.selectedClassDetail.set(null);
  }

  goToCheckout(id: string): void {
    this.router.navigate(['/masterclasses/checkout', id]);
  }

  goToPlayer(id: string): void {
    this.router.navigate(['/masterclasses/player', id]);
  }

  goToMentorProfile(authorId?: string): void {
    if (authorId) {
      this.router.navigate(['/mentee/mentor', authorId]);
    } else {
      this.router.navigate(['/mentors']);
    }
  }

  submitTopicRequest(): void {
    if (!this.requestTopic().trim()) return;
    this.requestSubmitted.set(true);
    setTimeout(() => {
      this.showRequestModal.set(false);
      this.requestSubmitted.set(false);
      this.requestTopic.set('');
      this.requestEmail.set('');
    }, 2000);
  }
}

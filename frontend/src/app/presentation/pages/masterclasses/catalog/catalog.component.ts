import { Component, inject, OnInit, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink, ActivatedRoute } from '@angular/router';
import { forkJoin, of } from 'rxjs';
import { catchError } from 'rxjs/operators';
import { ContentRepository } from '@core/domain/repositories/content.repository';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';

export interface MasterclassItem {
  id: string;
  title: string;
  instructor: string;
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
  lessons?: { num: number; title: string; subtitle?: string; duration?: string }[];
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

  readonly categories = computed(() => {
    const set = new Set<string>();
    set.add('All');
    for (const c of this.classes()) {
      if (c.category) set.add(c.category);
      if (c.tags) {
        c.tags.forEach(t => {
          if (['Distributed Systems', 'Go', 'AI', 'RAG', 'TypeScript', 'Clean Architecture', 'Frontend', 'Kafka', 'System Architecture'].some(k => t.toLowerCase().includes(k.toLowerCase()))) {
            set.add(t);
          }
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
        c.instructor.toLowerCase().includes(query) ||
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
      mentors: this.mentorRepo.searchMentors().pipe(catchError(() => of([])))
    }).subscribe({
      next: ({ content, mentors }) => {
        this.isLoading.set(false);
        if (content && content.length > 0) {
          const mentorMap = new Map<string, any>();
          (mentors || []).forEach(m => {
            if (m.id) mentorMap.set(m.id, m);
            if ((m as any).userId) mentorMap.set((m as any).userId, m);
          });

          const liveItems: MasterclassItem[] = content.map((it, idx) => {
            const matchedMentor = mentorMap.get(it.authorId);
            const instName = matchedMentor ? matchedMentor.name : (it.authorName || 'Staff Systems Architect');
            const instTitle = matchedMentor ? matchedMentor.title : 'Principal Engineer';
            const instCompany = matchedMentor ? matchedMentor.company : 'Cloud Platform';
            const instAva = matchedMentor?.avatarUrl || it.authorAvatar || `/images/avatars/ph${(idx % 6) + 1}.jpg`;
            const rating = matchedMentor?.rating || 4.95;
            const reviewCount = matchedMentor?.reviewCount || 42;

            const primaryCat = it.tags?.[0] || it.type || 'Engineering Architecture';
            const durMinutes = it.durationMinutes || (50 + idx * 25);
            const durFormatted = `${Math.floor(durMinutes / 60)}h ${durMinutes % 60}m`;
            const isAdvanced = it.tags?.some(t =>
              ['kafka', 'distributed', 'rag', 'architecture', 'concurrency'].some(k => t.toLowerCase().includes(k))
            );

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
              price: 95,
              bgClass: `ph${(idx % 6) + 1}`,
              description: it.summary || it.body || '',
              duration: durFormatted,
              level: isAdvanced ? 'Advanced Staff+' : 'Intermediate',
              lessonsCount: 4,
              tags: it.tags || [],
              lessons: [
                { num: 1, title: 'Architecture Blueprint & Foundational Design', subtitle: 'Core primitives, distributed semantics, and topology', duration: '25m' },
                { num: 2, title: 'High-Throughput Production Implementation', subtitle: 'Zero-data-loss patterns, concurrency controls, and state persistence', duration: '35m' },
                { num: 3, title: 'Failure Modes, Chaos Testing & Resiliency', subtitle: 'Handling partitioning, cascading degradation, and circuit breakers', duration: '25m' },
                { num: 4, title: 'Production Runbook & Verification Checklist', subtitle: 'Observability alerts, SLO budgets, and operational playbooks', duration: '20m' }
              ]
            };
          });
          this.classes.set(liveItems);

          const id = this.route.snapshot.paramMap.get('id');
          if (id) {
            this.openDetail(id);
          }
        } else {
          this.classes.set([]);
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
      this.router.navigate(['/member/mentor-profile'], { queryParams: { id: authorId } });
    } else {
      this.router.navigate(['/member/mentor-profile']);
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

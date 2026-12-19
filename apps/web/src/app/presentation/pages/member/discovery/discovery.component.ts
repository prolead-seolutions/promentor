import { Component, computed, signal, inject, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { PurpleVerifiedTickComponent } from '@presentation/components/purple-verified-tick.component';
import { RouterLink } from '@angular/router';
import { SearchMentorsUseCase } from '@core/usecases/mentors/mentor.usecases';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';
import { Mentor } from '@core/domain/models/mentor.model';

@Component({
  selector: 'app-discovery',
  standalone: true,
  imports: [CommonModule, RouterLink, PurpleVerifiedTickComponent],
  templateUrl: './discovery.component.html',
  styleUrl: './discovery.component.scss'
})
export class DiscoveryComponent implements OnInit {
  private readonly searchMentorsUseCase = inject(SearchMentorsUseCase);
  private readonly mentorRepo = inject(MentorRepository);

  readonly searchQuery = signal('');
  readonly selectedFilter = signal('All topics');
  readonly sortBy = signal<'match' | 'rating' | 'price-asc' | 'price-desc'>('match');
  readonly mentors = signal<Mentor[]>([]);
  readonly bookmarkedIds = signal<Set<string>>(new Set());

  readonly filterOptions = [
    'All topics',
    'Saved / Bookmarks',
    'Leadership',
    'Architecture',
    'Distributed Systems',
    'Under $200'
  ];

  readonly sortOptions = [
    { label: 'Best match', value: 'match' as const },
    { label: 'Highest rated', value: 'rating' as const },
    { label: 'Price: low to high', value: 'price-asc' as const },
    { label: 'Price: high to low', value: 'price-desc' as const }
  ];

  private searchDebounceTimer: any = null;

  ngOnInit(): void {
    try {
      const saved = localStorage.getItem('pm_bookmarked_mentors');
      if (saved) {
        this.bookmarkedIds.set(new Set(JSON.parse(saved)));
      }
    } catch {
      // Ignore localStorage errors
    }
    this.fetchFromBackend('', this.selectedFilter());
  }

  readonly bestMatch = computed(() => {
    const list = this.mentors();
    if (!list.length) return null;
    return [...list].sort((a, b) => (b.matchScore || 0) - (a.matchScore || 0))[0];
  });

  readonly filteredMentors = computed(() => {
    let list = this.mentors();
    const filter = this.selectedFilter();

    if (filter === 'Saved / Bookmarks') {
      list = list.filter(m => this.bookmarkedIds().has(m.id));
    } else if (filter === 'Under $200') {
      list = list.filter(m => (m.ratePerHour || 0) <= 200);
    } else if (filter !== 'All topics') {
      list = list.filter(m =>
        (m.industry && m.industry.toLowerCase().includes(filter.toLowerCase())) ||
        (m.title && m.title.toLowerCase().includes(filter.toLowerCase())) ||
        (m.topics && m.topics.some(t => t.toLowerCase().includes(filter.toLowerCase())))
      );
    }

    const q = this.searchQuery().toLowerCase().trim();
    if (q) {
      list = list.filter(m =>
        m.name.toLowerCase().includes(q) ||
        m.title.toLowerCase().includes(q) ||
        (m.company && m.company.toLowerCase().includes(q)) ||
        (m.topics && m.topics.some(t => t.toLowerCase().includes(q)))
      );
    }

    // Apply sorting
    const sort = this.sortBy();
    return [...list].sort((a, b) => {
      if (sort === 'rating') {
        const diff = (b.rating || 0) - (a.rating || 0);
        return diff !== 0 ? diff : (b.reviewsCount || 0) - (a.reviewsCount || 0);
      }
      if (sort === 'price-asc') {
        return (a.ratePerHour || 0) - (b.ratePerHour || 0);
      }
      if (sort === 'price-desc') {
        return (b.ratePerHour || 0) - (a.ratePerHour || 0);
      }
      return (b.matchScore || 0) - (a.matchScore || 0);
    });
  });

  onSearch(event: Event): void {
    const target = event.target as HTMLInputElement;
    const query = target.value;
    this.searchQuery.set(query);

    clearTimeout(this.searchDebounceTimer);
    this.searchDebounceTimer = setTimeout(() => {
      this.fetchFromBackend(query, this.selectedFilter());
    }, 280);
  }

  clearSearch(): void {
    this.searchQuery.set('');
    this.fetchFromBackend('', this.selectedFilter());
  }

  setFilter(filter: string): void {
    this.selectedFilter.set(filter);
    this.fetchFromBackend(this.searchQuery(), filter);
  }

  setSort(sort: 'match' | 'rating' | 'price-asc' | 'price-desc'): void {
    this.sortBy.set(sort);
  }

  toggleBookmark(id: string, event: MouseEvent): void {
    event.preventDefault();
    event.stopPropagation();
    const current = new Set(this.bookmarkedIds());
    if (current.has(id)) {
      current.delete(id);
      this.mentorRepo.removeFavorite(id).subscribe({ error: () => {} });
    } else {
      current.add(id);
      this.mentorRepo.addFavorite(id).subscribe({ error: () => {} });
    }
    this.bookmarkedIds.set(current);
    try {
      localStorage.setItem('pm_bookmarked_mentors', JSON.stringify(Array.from(current)));
    } catch {
      // Ignore
    }
  }

  isBookmarked(id: string): boolean {
    return this.bookmarkedIds().has(id);
  }

  private fetchFromBackend(query: string, filter: string): void {
    const maxPrice = filter === 'Under $200' ? 200 : undefined;
    const industry = filter !== 'All topics' && filter !== 'Under $200' ? filter : undefined;

    this.searchMentorsUseCase.execute({
      query: query.trim() || undefined,
      industry,
      maxPrice
    }).subscribe({
      next: (res) => {
        if (res && res.length > 0) {
          this.mentors.set(res);
        }
      },
      error: () => {}
    });
  }

  onImgError(event: Event): void {
    const img = event.target as HTMLImageElement;
    img.src = '/images/avatars/default.svg';
  }
}

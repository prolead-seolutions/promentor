import { Component, computed, signal, inject, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { SearchMentorsUseCase } from '@core/usecases/mentors/mentor.usecases';
import { Mentor } from '@core/domain/models/mentor.model';

@Component({
  selector: 'app-discovery',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './discovery.component.html',
  styleUrl: './discovery.component.scss'
})
export class DiscoveryComponent implements OnInit {
  private readonly searchMentorsUseCase = inject(SearchMentorsUseCase);

  readonly searchQuery = signal('');
  readonly selectedFilter = signal('All topics');
  readonly mentors = signal<Mentor[]>([]);

  readonly filterOptions = [
    'All topics',
    'Leadership',
    'Architecture',
    'Distributed Systems',
    'Under $200'
  ];

  private searchDebounceTimer: any = null;

  ngOnInit(): void {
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

    if (filter === 'Under $200') {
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
    return list;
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

  setFilter(filter: string): void {
    this.selectedFilter.set(filter);
    this.fetchFromBackend(this.searchQuery(), filter);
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
    img.src = '/images/avatars/ph1.jpg';
  }
}

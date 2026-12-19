import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { PurpleVerifiedTickComponent } from '@presentation/components/purple-verified-tick.component';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';
import { Mentor } from '@core/domain/models/mentor.model';
import { PLATFORM_PRICING_CONFIG } from '@core/config/platform-pricing.config';

@Component({
  selector: 'app-public-mentors',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink, PurpleVerifiedTickComponent],
  templateUrl: './mentors.component.html',
  styleUrl: './mentors.component.scss'
})
export class PublicMentorsComponent implements OnInit {
  private readonly mentorRepo = inject(MentorRepository);
  private readonly router = inject(Router);
  readonly pricing = PLATFORM_PRICING_CONFIG;

  readonly mentors = signal<Mentor[]>([]);
  readonly loading = signal<boolean>(true);
  readonly error = signal<string | null>(null);

  // Filters & State
  readonly searchTerm = signal<string>('');
  readonly selectedTopic = signal<string>('All');
  readonly selectedPriceRange = signal<string>('all');
  readonly sortBy = signal<'rating' | 'experience' | 'priceAsc' | 'priceDesc'>('rating');
  readonly selectedMentor = signal<Mentor | null>(null);

  readonly topicFilters = [
    'All',
    'Distributed Systems',
    'Engineering Leadership',
    'Staff+ Strategy',
    'Cloud Architecture',
    'Frontend & Web',
    'Go & Microservices',
    'Career Transition'
  ];

  readonly filteredMentors = computed(() => {
    let list = this.mentors();
    const query = this.searchTerm().trim().toLowerCase();
    const topic = this.selectedTopic();
    const priceRange = this.selectedPriceRange();
    const sort = this.sortBy();

    if (query) {
      list = list.filter(m =>
        m.name.toLowerCase().includes(query) ||
        m.title.toLowerCase().includes(query) ||
        m.company.toLowerCase().includes(query) ||
        m.bio.toLowerCase().includes(query) ||
        (m.topics && m.topics.some(t => t.toLowerCase().includes(query)))
      );
    }

    if (topic !== 'All') {
      list = list.filter(m => {
        if (m.industry && m.industry.toLowerCase().includes(topic.toLowerCase())) return true;
        if (m.topics && m.topics.some(t => t.toLowerCase().includes(topic.toLowerCase()))) return true;
        if (m.title && m.title.toLowerCase().includes(topic.toLowerCase())) return true;
        return false;
      });
    }

    if (priceRange === 'under150') {
      list = list.filter(m => m.ratePerHour < 150);
    } else if (priceRange === '150to250') {
      list = list.filter(m => m.ratePerHour >= 150 && m.ratePerHour <= 250);
    } else if (priceRange === '250plus') {
      list = list.filter(m => m.ratePerHour > 250);
    }

    return [...list].sort((a, b) => {
      if (sort === 'rating') return (b.rating || 0) - (a.rating || 0);
      if (sort === 'experience') return (b.experienceYears || 0) - (a.experienceYears || 0);
      if (sort === 'priceAsc') return (a.ratePerHour || 0) - (b.ratePerHour || 0);
      if (sort === 'priceDesc') return (b.ratePerHour || 0) - (a.ratePerHour || 0);
      return 0;
    });
  });

  ngOnInit(): void {
    this.loadMentors();
  }

  loadMentors(): void {
    this.loading.set(true);
    this.error.set(null);

    this.mentorRepo.searchMentors().subscribe({
      next: (data) => {
        this.mentors.set(data || []);
        this.loading.set(false);
      },
      error: (err) => {
        console.error('Failed to load mentors from backend:', err);
        this.error.set('Failed to load mentors. Please check your connection.');
        this.loading.set(false);
      }
    });
  }

  openMentorModal(mentor: Mentor): void {
    this.selectedMentor.set(mentor);
  }

  closeMentorModal(): void {
    this.selectedMentor.set(null);
  }

  bookMentor(mentor: Mentor): void {
    this.router.navigate(['/mentee/mentor', mentor.id]);
  }

  onAvatarError(event: Event): void {
    const img = event.target as HTMLImageElement;
    if (img) img.src = '/images/avatars/default.svg';
  }

  getInitials(name: string): string {
    if (!name) return 'PM';
    const parts = name.split(' ').filter(Boolean);
    if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
    return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
  }
}

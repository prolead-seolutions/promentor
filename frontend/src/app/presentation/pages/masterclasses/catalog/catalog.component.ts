import { Component, inject, OnInit, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, RouterLink, ActivatedRoute } from '@angular/router';
import { ContentRepository } from '@core/domain/repositories/content.repository';

export interface MasterclassItem {
  id: string;
  title: string;
  instructor: string;
  instructorTitle?: string;
  instructorAva?: string;
  category: string;
  rating?: number;
  price?: number;
  bgClass?: string;
  description: string;
  lessons?: { num: number; title: string; subtitle?: string; duration?: string }[];
}

@Component({
  selector: 'app-masterclass-catalog',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './catalog.component.html',
  styleUrl: './catalog.component.scss'
})
export class MasterclassCatalogComponent implements OnInit {
  private readonly contentRepo = inject(ContentRepository);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);

  activeTab = signal<'browse' | 'library'>('browse');
  selectedCategory = signal<string>('All');
  savedIds = signal<string[]>([]);
  selectedClassDetail = signal<MasterclassItem | null>(null);

  categories = ['All', 'Leadership', 'Design', 'Growth', 'Founder', 'Strategy', 'Communication'];

  classes = signal<MasterclassItem[]>([]);

  filteredClasses = computed(() => {
    const cat = this.selectedCategory();
    if (cat === 'All') return this.classes();
    return this.classes().filter(c => c.category.toLowerCase().includes(cat.toLowerCase()) || cat.toLowerCase().includes(c.category.toLowerCase()));
  });

  savedClasses = computed(() => {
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

    // Check if query param or route has a class id
    this.route.paramMap.subscribe(params => {
      const id = params.get('id');
      if (id) {
        this.openDetail(id);
      }
    });

    this.contentRepo.browseContent().subscribe({
      next: (items) => {
        if (items && items.length > 0) {
          const liveItems: MasterclassItem[] = items.map((it, idx) => ({
            id: it.id,
            title: it.title,
            instructor: it.authorName || 'Expert Mentor',
            instructorTitle: 'Executive Mentor',
            instructorAva: it.authorAvatar || 'ph' + (idx % 8 + 1),
            category: (it.tags && it.tags[0]) || it.type || 'Strategy',
            price: 95,
            bgClass: 'ph' + (idx % 8 + 1),
            description: it.summary || it.body || ''
          }));
          this.classes.set(liveItems);
        } else {
          this.classes.set([]);
        }
      },
      error: () => {
        this.classes.set([]);
      }
    });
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
}

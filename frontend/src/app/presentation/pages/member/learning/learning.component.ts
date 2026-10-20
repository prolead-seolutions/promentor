import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { ContentRepository } from '@core/domain/repositories/content.repository';
import { ContentItem } from '@core/domain/models/content.model';

@Component({
  selector: 'app-learning',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './learning.component.html',
  styleUrl: './learning.component.scss'
})
export class LearningComponent implements OnInit {
  private readonly contentRepo = inject(ContentRepository);

  readonly items = signal<ContentItem[]>([]);
  readonly featured = signal<ContentItem | null>(null);

  ngOnInit(): void {
    this.contentRepo.browseContent().subscribe({
      next: (list) => {
        if (list && list.length > 0) {
          this.featured.set(list[0]);
          this.items.set(list);
        }
      }
    });
  }

  getPhBg(index: number): string {
    const bgs = ['phM', 'phO', 'ph4', 'ph8'];
    return bgs[index % bgs.length];
  }
}

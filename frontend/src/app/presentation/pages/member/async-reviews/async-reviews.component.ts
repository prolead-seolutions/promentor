import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AsyncReviewRepository } from '@core/domain/repositories/async-review.repository';
import { MentorRepository } from '@core/domain/repositories/mentor.repository';
import { AsyncReview } from '@core/domain/models/async-review.model';
import { Mentor } from '@core/domain/models/mentor.model';
import { AppStore } from '@presentation/state/app.store';

@Component({
  selector: 'app-async-reviews',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './async-reviews.component.html',
  styleUrl: './async-reviews.component.scss'
})
export class AsyncReviewsComponent implements OnInit {
  private readonly reviewRepo = inject(AsyncReviewRepository);
  private readonly mentorRepo = inject(MentorRepository);
  readonly store = inject(AppStore);

  teardowns = signal<AsyncReview[]>([]);
  mentors = signal<Mentor[]>([]);
  loading = signal<boolean>(true);
  submitting = signal<boolean>(false);
  activeModal = signal<boolean>(false);
  selectedTeardown = signal<AsyncReview | null>(null);

  // New Request Form Signals
  newRequestMentorId = signal<string>('');
  newRequestTitle = signal<string>('');
  newRequestDeliverableUrl = signal<string>('');
  newRequestDescription = signal<string>('');
  newRequestTargetResponseHours = signal<number>(48);

  // Mentor Delivery Form Signals
  deliveryVideoUrl = signal<string>('');
  deliveryFeedback = signal<string>('');
  deliverySubmitting = signal<boolean>(false);

  // Mentee Rating Form Signal
  reviewRating = signal<number>(5);

  ngOnInit(): void {
    this.loadTeardowns();
    this.mentorRepo.getFeaturedMentors().subscribe(list => {
      this.mentors.set(list || []);
      if (list && list.length > 0 && !this.newRequestMentorId()) {
        this.newRequestMentorId.set(list[0].id);
      }
    });
  }

  loadTeardowns(): void {
    this.loading.set(true);
    this.reviewRepo.listTeardowns().subscribe({
      next: (data) => {
        this.teardowns.set(data || []);
        this.loading.set(false);
      },
      error: () => {
        this.loading.set(false);
      }
    });
  }

  openNewRequestModal(): void {
    this.activeModal.set(true);
  }

  closeModal(): void {
    this.activeModal.set(false);
  }

  submitRequest(): void {
    const title = this.newRequestTitle().trim();
    const deliverableUrl = this.newRequestDeliverableUrl().trim();
    if (!title || !deliverableUrl) return;
    this.submitting.set(true);

    this.reviewRepo.requestTeardown({
      mentorId: this.newRequestMentorId(),
      title,
      deliverableUrl,
      description: this.newRequestDescription(),
      targetResponseHours: this.newRequestTargetResponseHours()
    }).subscribe({
      next: (created) => {
        this.teardowns.update(list => [created, ...list]);
        this.submitting.set(false);
        this.closeModal();
        this.newRequestTitle.set('');
        this.newRequestDeliverableUrl.set('');
        this.newRequestDescription.set('');
      },
      error: () => {
        this.submitting.set(false);
      }
    });
  }

  selectTeardown(t: AsyncReview): void {
    this.selectedTeardown.set(t);
  }

  closeDetail(): void {
    this.selectedTeardown.set(null);
  }

  submitDelivery(): void {
    const t = this.selectedTeardown();
    const feedback = this.deliveryFeedback().trim();
    if (!t || !feedback) return;
    this.deliverySubmitting.set(true);

    this.reviewRepo.deliverTeardown(t.id, this.deliveryVideoUrl(), feedback).subscribe({
      next: (updated) => {
        this.deliverySubmitting.set(false);
        this.selectedTeardown.set(updated);
        this.teardowns.update(list => list.map(item => item.id === updated.id ? updated : item));
      },
      error: () => {
        this.deliverySubmitting.set(false);
      }
    });
  }

  submitRating(): void {
    const t = this.selectedTeardown();
    if (!t) return;

    this.reviewRepo.rateTeardown(t.id, this.reviewRating()).subscribe({
      next: (updated) => {
        this.selectedTeardown.set(updated);
        this.teardowns.update(list => list.map(item => item.id === updated.id ? updated : item));
      }
    });
  }
}

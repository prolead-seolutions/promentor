import { Component, inject, signal, computed } from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import { CommonModule } from '@angular/common';
import { AppStore } from '@presentation/state/app.store';
import { UserRepository } from '@core/domain/repositories/user.repository';

@Component({
  selector: 'app-mentor-activation',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './activation.component.html',
  styleUrl: './activation.component.scss'
})
export class MentorActivationComponent {
  private readonly router = inject(Router);
  private readonly store = inject(AppStore);
  private readonly userRepo = inject(UserRepository);

  readonly orientationWatched = signal<boolean>(false);
  readonly showOrientationModal = signal<boolean>(false);
  readonly publishing = signal<boolean>(false);
  readonly errorMessage = signal<string>('');

  readonly userName = computed(() => {
    const name = this.store.currentUser().name;
    return name && name !== 'Platform Member' && name !== 'Platform Mentee' ? name.split(' ')[0] : 'Mentor';
  });

  openOrientation(): void {
    this.showOrientationModal.set(true);
  }

  closeOrientation(): void {
    this.showOrientationModal.set(false);
  }

  completeOrientation(): void {
    this.orientationWatched.set(true);
    this.closeOrientation();
    this.userRepo.completeOnboardingStep('orientation').subscribe({
      error: () => {}
    });
  }

  publishProfile(): void {
    this.publishing.set(true);
    this.errorMessage.set('');
    this.userRepo.updateProfile({
      bio: 'Verified Executive Mentor on ProMentor'
    }).subscribe({
      next: () => {
        this.publishing.set(false);
        this.store.switchRole('mentor');
        this.router.navigate(['/mentor/dashboard']);
      },
      error: (err: any) => {
        this.publishing.set(false);
        this.errorMessage.set(err?.error?.error || err?.error?.message || 'Failed to publish profile. Please check your connection and try again.');
      }
    });
  }
}

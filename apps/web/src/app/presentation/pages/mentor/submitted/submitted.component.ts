import { Component, inject, computed, signal, OnInit } from '@angular/core';
import { RouterLink, ActivatedRoute, Router } from '@angular/router';
import { CommonModule } from '@angular/common';
import { AppStore } from '@presentation/state/app.store';
import { UserRepository } from '@core/domain/repositories/user.repository';

@Component({
  selector: 'app-mentor-submitted',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './submitted.component.html',
  styleUrl: './submitted.component.scss'
})
export class MentorSubmittedComponent implements OnInit {
  private readonly store = inject(AppStore);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly userRepo = inject(UserRepository);

  readonly notice = signal<string | null>(null);
  readonly checkingStatus = signal<boolean>(false);
  readonly statusMessage = signal<string | null>(null);

  readonly isApproved = computed(() => !!this.store.currentUser().isMentorApproved);

  readonly userName = computed(() => {
    const name = this.store.currentUser().name;
    return name && name !== 'Platform Member' && name !== 'Platform Mentee' ? name.split(' ')[0] : 'Mentor';
  });

  readonly userEmail = computed(() => {
    const email = this.store.currentUser().email;
    return email && email !== 'member@promentor.io' && email !== 'mentee@promentor.io' ? email : 'your registered email';
  });

  readonly appId = computed(() => {
    const id = this.store.currentUser().id;
    return id ? `PM-APP-${id.slice(-4).toUpperCase()}` : 'PM-APP-8492';
  });

  ngOnInit(): void {
    const q = this.route.snapshot.queryParams;
    if (q['notice'] === 'pending_approval') {
      this.notice.set('pending_approval');
    }
    this.userRepo.getMe().subscribe({
      next: (user) => {
        if (user && user.id) {
          this.store.currentUser.set(user);
        }
      },
      error: () => {}
    });
  }

  refreshStatus(): void {
    this.checkingStatus.set(true);
    this.statusMessage.set(null);

    this.userRepo.getMe().subscribe({
      next: (user) => {
        this.checkingStatus.set(false);
        this.store.currentUser.set(user);

        if (user.isMentorApproved) {
          this.statusMessage.set('Congratulations! Your mentor accreditation has been approved. You now have full access to your Mentor Dashboard.');
        } else {
          this.statusMessage.set('Application is currently in queue with the Accreditation Committee. Typically processed within 24–48 business hours.');
        }
      },
      error: () => {
        this.checkingStatus.set(false);
        this.statusMessage.set('Unable to reach server to refresh status. Please try again in a moment.');
      }
    });
  }

  goToDashboard(): void {
    this.router.navigate(['/mentor/dashboard']);
  }
}

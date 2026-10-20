import { Component, inject, computed } from '@angular/core';
import { RouterLink } from '@angular/router';
import { CommonModule } from '@angular/common';
import { AppStore } from '@presentation/state/app.store';

@Component({
  selector: 'app-mentor-submitted',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './submitted.component.html',
  styleUrl: './submitted.component.scss'
})
export class MentorSubmittedComponent {
  private readonly store = inject(AppStore);

  readonly userName = computed(() => {
    const name = this.store.currentUser().name;
    return name && name !== 'Platform Member' ? name.split(' ')[0] : 'Mentor';
  });

  readonly userEmail = computed(() => {
    const email = this.store.currentUser().email;
    return email && email !== 'member@promentor.io' ? email : 'your registered email';
  });

  readonly appId = computed(() => {
    const id = this.store.currentUser().id;
    return id ? `PM-APP-${id.slice(-4).toUpperCase()}` : 'PM-APP-8492';
  });
}

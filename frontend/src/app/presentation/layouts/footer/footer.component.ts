import { Component, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { FormsModule } from '@angular/forms';

@Component({
  selector: 'app-footer',
  standalone: true,
  imports: [CommonModule, RouterLink, FormsModule],
  templateUrl: './footer.component.html',
  styleUrl: './footer.component.scss'
})
export class FooterComponent {
  email = '';
  subscribed = signal<boolean>(false);

  onSubmit(e: Event): void {
    e.preventDefault();
    if (this.email.trim()) {
      this.subscribed.set(true);
      this.email = '';
    }
  }
}

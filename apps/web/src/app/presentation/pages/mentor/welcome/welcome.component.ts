import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';
import { CommonModule } from '@angular/common';
import { PLATFORM_PRICING_CONFIG } from '@core/config/platform-pricing.config';

@Component({
  selector: 'app-mentor-welcome',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './welcome.component.html',
  styleUrl: './welcome.component.scss'
})
export class MentorWelcomeComponent {
  readonly pricing = PLATFORM_PRICING_CONFIG;
}

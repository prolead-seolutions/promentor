import { Component, Input } from '@angular/core';

@Component({
  selector: 'app-purple-verified-tick',
  standalone: true,
  template: `
    @if (active) {
      <span
        class="purple-verified-tick"
        title="Purple Verified Mentor (Certification Approved)"
        aria-label="Purple Verified Mentor"
        style="display:inline-flex;align-items:center;justify-content:center;vertical-align:middle;margin-left:5px;flex-shrink:0"
      >
        <svg [attr.width]="size" [attr.height]="size" viewBox="0 0 24 24" aria-hidden="true">
          <path
            fill="#7C3AED"
            d="M12 2l2.4 3.6L18.7 4l-.2 4.3L22 10.6l-2.6 3.4L20.4 18l-4.2.9L14.5 23 12 20.5 9.5 23l-1.7-4.1L3.6 18l1-4L2 10.6l3.5-2.3L5.3 4l4.3 1.6L12 2z"
          />
          <path
            fill="none"
            stroke="#ffffff"
            stroke-width="2.2"
            stroke-linecap="round"
            stroke-linejoin="round"
            d="M9.2 12.4l2 2 3.8-4.4"
          />
        </svg>
      </span>
    }
  `
})
export class PurpleVerifiedTickComponent {
  @Input() active = false;
  @Input() size = 16;
}

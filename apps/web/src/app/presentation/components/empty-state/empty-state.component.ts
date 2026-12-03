import { Component, Input, Output, EventEmitter } from '@angular/core';
import { CommonModule } from '@angular/common';

@Component({
  selector: 'app-empty-state',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="empty-state-card">
      <div class="empty-icon-box">
        <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
          <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"></path>
          <path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"></path>
        </svg>
      </div>
      <h3 class="empty-title">{{ title }}</h3>
      @if (description) {
        <p class="empty-desc">{{ description }}</p>
      }
      @if (actionLabel) {
        <button type="button" class="btn btn-blue empty-btn" (click)="action.emit()">
          {{ actionLabel }}
        </button>
      }
    </div>
  `,
  styles: [`
    :host {
      display: block;
      width: 100%;
    }
    .empty-state-card {
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      text-align: center;
      padding: 48px 24px;
      background: var(--surface, #ffffff);
      border-radius: 14px;
      border: 1px dashed var(--line-2, #e5e7eb);
    }
    .empty-icon-box {
      width: 56px;
      height: 56px;
      border-radius: 14px;
      background: var(--surface-card, #f8fafc);
      border: 1px solid var(--line, #e2e8f0);
      color: var(--muted, #64748b);
      display: flex;
      align-items: center;
      justify-content: center;
      margin-bottom: 16px;
      box-shadow: 0 2px 4px rgba(0, 0, 0, 0.02);
    }
    .empty-title {
      font-size: 16px;
      font-weight: 700;
      color: var(--ink, #0f172a);
      margin: 0 0 6px 0;
    }
    .empty-desc {
      font-size: 13.5px;
      color: var(--muted, #64748b);
      max-width: 440px;
      margin: 0 0 18px 0;
      line-height: 1.5;
    }
    .empty-btn {
      font-size: 13px;
      font-weight: 600;
    }
  `]
})
export class EmptyStateComponent {
  @Input() title: string = 'No data available';
  @Input() description: string = '';
  @Input() actionLabel: string = '';
  @Output() action = new EventEmitter<void>();
}

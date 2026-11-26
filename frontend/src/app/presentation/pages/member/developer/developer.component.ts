import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { DeveloperRepository } from '@core/domain/repositories/developer.repository';
import { APIKey, WebhookSubscription } from '@core/domain/models/developer.model';

@Component({
  selector: 'app-developer-portal',
  standalone: true,
  imports: [CommonModule, FormsModule],
  template: `
    <div class="dev-portal" style="max-width:960px;margin:0 auto;padding:24px;">
      <h1>Developer Platform</h1>
      <p style="opacity:.75;margin-bottom:24px;">Manage API keys and webhook subscriptions for ProMentor integrations.</p>

      @if (notice()) {
        <div style="padding:12px 16px;border-radius:8px;background:rgba(79,70,229,.12);margin-bottom:16px;">
          {{ notice() }}
        </div>
      }

      <section style="margin-bottom:32px;padding:20px;border:1px solid rgba(148,163,184,.25);border-radius:12px;">
        <h2>API Keys</h2>
        <div style="display:flex;gap:8px;margin:12px 0;">
          <input class="input" type="text" placeholder="Key label (e.g. CI Pipeline)" [ngModel]="newKeyName()" (ngModelChange)="newKeyName.set($event)" />
          <button class="btn btn-primary" (click)="createKey()" [disabled]="!newKeyName().trim()">Generate Key</button>
        </div>
        @if (revealedKey()) {
          <div style="padding:10px 14px;border-radius:8px;background:rgba(16,185,129,.12);margin-bottom:12px;font-family:monospace;word-break:break-all;">
            New Secret Key (copy now, shown once): <strong>{{ revealedKey() }}</strong>
          </div>
        }
        @for (k of apiKeys(); track k.id) {
          <div style="display:flex;justify-content:space-between;align-items:center;padding:10px 0;border-top:1px solid rgba(148,163,184,.18);">
            <div>
              <strong>{{ k.name }}</strong>
              <span style="margin-left:8px;opacity:.7;font-family:monospace;">{{ k.keyPrefix }}...</span>
            </div>
            <button class="btn btn-ghost btn-sm" (click)="deleteKey(k.id)">Revoke</button>
          </div>
        } @empty {
          <p style="opacity:.65;">No API keys issued yet.</p>
        }
      </section>

      <section style="padding:20px;border:1px solid rgba(148,163,184,.25);border-radius:12px;">
        <h2>Webhooks</h2>
        <div style="display:flex;gap:8px;margin:12px 0;flex-wrap:wrap;">
          <input class="input" type="url" placeholder="https://example.com/webhooks/promentor" [ngModel]="webhookUrl()" (ngModelChange)="webhookUrl.set($event)" style="flex:1;min-width:260px;" />
          <input class="input" type="text" placeholder="Events (comma-separated)" [ngModel]="webhookEvents()" (ngModelChange)="webhookEvents.set($event)" />
          <button class="btn btn-primary" (click)="registerWebhook()" [disabled]="!webhookUrl().trim()">Register</button>
        </div>
        @for (w of webhooks(); track w.id) {
          <div style="display:flex;justify-content:space-between;align-items:center;padding:10px 0;border-top:1px solid rgba(148,163,184,.18);">
            <div>
              <strong>{{ w.targetUrl }}</strong>
              <div style="font-size:12px;opacity:.7;">Events: {{ (w.eventTypes || []).join(', ') || 'all' }}</div>
            </div>
            <button class="btn btn-ghost btn-sm" (click)="deleteWebhook(w.id)">Delete</button>
          </div>
        } @empty {
          <p style="opacity:.65;">No webhooks registered.</p>
        }
      </section>
    </div>
  `
})
export class DeveloperPortalComponent implements OnInit {
  private readonly devRepo = inject(DeveloperRepository);

  readonly apiKeys = signal<APIKey[]>([]);
  readonly webhooks = signal<WebhookSubscription[]>([]);
  readonly newKeyName = signal('');
  readonly revealedKey = signal<string | null>(null);
  readonly webhookUrl = signal('');
  readonly webhookEvents = signal('session.booked,session.completed');
  readonly notice = signal<string | null>(null);

  ngOnInit(): void {
    this.loadAll();
  }

  loadAll(): void {
    this.devRepo.listAPIKeys().subscribe({ next: list => this.apiKeys.set(list), error: () => {} });
    this.devRepo.listWebhooks().subscribe({ next: list => this.webhooks.set(list), error: () => {} });
  }

  createKey(): void {
    const name = this.newKeyName().trim();
    if (!name) return;
    this.devRepo.createAPIKey(name).subscribe({
      next: res => {
        this.revealedKey.set(res.fullSecretKey || (res as any).api_key || null);
        this.newKeyName.set('');
        this.notice.set(`API key "${name}" created.`);
        this.loadAll();
      },
      error: () => this.notice.set('Failed to create API key.')
    });
  }

  deleteKey(id: string): void {
    this.devRepo.deleteAPIKey(id).subscribe({
      next: () => {
        this.notice.set('API key revoked.');
        this.loadAll();
      }
    });
  }

  registerWebhook(): void {
    const url = this.webhookUrl().trim();
    if (!url) return;
    const events = this.webhookEvents().split(',').map(s => s.trim()).filter(Boolean);
    this.devRepo.registerWebhook(url, events).subscribe({
      next: () => {
        this.webhookUrl.set('');
        this.notice.set('Webhook registered.');
        this.loadAll();
      },
      error: () => this.notice.set('Failed to register webhook.')
    });
  }

  deleteWebhook(id: string): void {
    this.devRepo.deleteWebhook(id).subscribe({
      next: () => {
        this.notice.set('Webhook deleted.');
        this.loadAll();
      }
    });
  }
}

import { Injectable, inject, signal } from '@angular/core';
import { ApiClient } from '../api/api-client.service';

@Injectable({
  providedIn: 'root'
})
export class CoachStatusService {
  private readonly api = inject(ApiClient);
  private loaded = false;

  readonly configured = signal<boolean>(false);
  readonly checked = signal<boolean>(false);

  load(): void {
    if (this.loaded) return;
    this.loaded = true;
    this.api.get<{ configured?: boolean }>('/sessions/ai-copilot/status').subscribe({
      next: (res) => {
        this.configured.set(!!res?.configured);
        this.checked.set(true);
      },
      error: () => {
        this.configured.set(false);
        this.checked.set(true);
      }
    });
  }
}

import { Injectable, signal, inject } from '@angular/core';
import { DOCUMENT } from '@angular/common';
import { environment } from '@env/environment';

@Injectable({
  providedIn: 'root'
})
export class PwaService {
  private readonly document = inject(DOCUMENT);

  readonly canInstall = signal<boolean>(false);
  readonly showInstallBanner = signal<boolean>(false);
  readonly isOnline = signal<boolean>(typeof navigator !== 'undefined' ? navigator.onLine : true);
  readonly updateAvailable = signal<boolean>(false);
  readonly isInstalled = signal<boolean>(false);

  private deferredPrompt: any = null;

  constructor() {
    this.initPwaListeners();
  }

  private isDismissed(): boolean {
    try {
      return typeof localStorage !== 'undefined' && localStorage.getItem('pm_pwa_dismissed') === 'true';
    } catch {
      return false;
    }
  }

  private initPwaListeners(): void {
    if (typeof window === 'undefined') return;

    // Detect online / offline connectivity transitions
    window.addEventListener('online', () => this.isOnline.set(true));
    window.addEventListener('offline', () => this.isOnline.set(false));

    // Listen for beforeinstallprompt event — never auto-open an intrusive banner.
    window.addEventListener('beforeinstallprompt', (e: Event) => {
      e.preventDefault();
      this.deferredPrompt = e;
      if (!this.isDismissed()) {
        this.canInstall.set(true);
      }
    });

    // Listen for successful installation
    window.addEventListener('appinstalled', () => {
      this.isInstalled.set(true);
      this.canInstall.set(false);
      this.showInstallBanner.set(false);
      this.deferredPrompt = null;
    });

    // Register Service Worker in production
    this.registerServiceWorker();
  }

  private registerServiceWorker(): void {
    if (typeof navigator !== 'undefined' && 'serviceWorker' in navigator) {
      if (!environment.production) {
        // In development, never run the service worker: its cache-first script
        // strategy serves stale bundles and hides code changes. Remove any
        // previously registered worker and its caches.
        navigator.serviceWorker.getRegistrations().then((regs) => regs.forEach((r) => r.unregister()));
        if (typeof caches !== 'undefined') {
          caches.keys().then((keys) => keys.forEach((k) => caches.delete(k)));
        }
        return;
      }
      window.addEventListener('load', () => {
        navigator.serviceWorker
          .register('/sw.js')
          .then((registration) => {
            // Check for updates
            registration.onupdatefound = () => {
              const installingWorker = registration.installing;
              if (installingWorker) {
                installingWorker.onstatechange = () => {
                  if (installingWorker.state === 'installed' && navigator.serviceWorker.controller) {
                    this.updateAvailable.set(true);
                  }
                };
              }
            };
          })
          .catch((err) => {
            console.warn('[PWA] ServiceWorker registration failed:', err);
          });
      });
    }
  }

  openInstallBanner(): void {
    if (this.canInstall() && !this.isDismissed()) {
      this.showInstallBanner.set(true);
    }
  }

  async promptInstall(): Promise<boolean> {
    if (!this.deferredPrompt) {
      return false;
    }

    this.deferredPrompt.prompt();
    const { outcome } = await this.deferredPrompt.userChoice;
    this.deferredPrompt = null;
    this.canInstall.set(false);
    this.showInstallBanner.set(false);
    return outcome === 'accepted';
  }

  dismissInstall(): void {
    this.showInstallBanner.set(false);
    this.canInstall.set(false);
    try {
      if (typeof localStorage !== 'undefined') {
        localStorage.setItem('pm_pwa_dismissed', 'true');
      }
    } catch {}
  }

  applyUpdate(): void {
    if (typeof navigator !== 'undefined' && 'serviceWorker' in navigator) {
      navigator.serviceWorker.ready.then((registration) => {
        if (registration.waiting) {
          registration.waiting.postMessage({ type: 'SKIP_WAITING' });
        }
        window.location.reload();
      });
    }
  }
}

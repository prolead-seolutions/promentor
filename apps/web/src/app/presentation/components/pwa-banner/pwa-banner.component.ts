import { Component, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { PwaService } from '../../../core/infrastructure/services/pwa.service';

@Component({
  selector: 'app-pwa-banner',
  standalone: true,
  imports: [CommonModule],
  template: `
    <!-- Offline Indicator Bar -->
    @if (!pwa.isOnline()) {
      <aside class="pwa-offline-bar" role="status" aria-live="polite">
        <svg class="pwa-icon-spin" fill="none" viewBox="0 0 24 24" stroke="currentColor" width="16" height="16">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M18.364 5.636a9 9 0 010 12.728m0 0l-2.829-2.829m2.829 2.829L21 21M15.536 8.464a5 5 0 010 7.072m0 0l-2.829-2.829m-4.243 4.243a5 5 0 01-1.414-3.536m0 0A5 5 0 018.464 8.464m0 0L3 3" />
        </svg>
        <span>You are currently browsing offline. Cached mentorship resources remain available.</span>
      </aside>
    }

    <!-- New Version Update Pill -->
    @if (pwa.updateAvailable()) {
      <div class="pwa-update-card" role="alert">
        <div class="pwa-update-info">
          <div class="pwa-update-badge">
            <svg fill="none" viewBox="0 0 24 24" stroke="currentColor" width="16" height="16">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
            </svg>
          </div>
          <div>
            <div class="pwa-title">App Update Ready</div>
            <div class="pwa-desc">New improvements are available.</div>
          </div>
        </div>
        <button type="button" (click)="pwa.applyUpdate()" class="pwa-btn-primary">
          Reload
        </button>
      </div>
    }

    <!-- 1-Click PWA Install Prompt Banner (only on explicit user trigger) -->
    @if (pwa.showInstallBanner()) {
      <div class="pwa-install-card" role="dialog" aria-label="Install ProMentor App">
        <img src="/icons/icon-192x192.png" alt="ProMentor App Icon" class="pwa-app-icon" />
        <div class="pwa-install-body">
          <div class="pwa-install-title">Install ProMentor</div>
          <div class="pwa-install-sub">Fast launch, offline prep & notifications</div>
        </div>
        <div class="pwa-install-actions">
          <button type="button" (click)="pwa.promptInstall()" class="pwa-btn-install">
            Install
          </button>
          <button type="button" (click)="pwa.dismissInstall()" aria-label="Dismiss install prompt" class="pwa-btn-dismiss">
            <svg fill="none" viewBox="0 0 24 24" stroke="currentColor" width="14" height="14">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>
      </div>
    }
  `,
  styles: [`
    :host {
      display: block;
    }

    /* Floating Offline Bar */
    .pwa-offline-bar {
      position: fixed;
      top: 0;
      left: 0;
      right: 0;
      z-index: 99999;
      background: #F8C040;
      color: #101A3A;
      padding: 8px 16px;
      font-size: 12px;
      font-weight: 700;
      display: flex;
      align-items: center;
      justify-content: center;
      gap: 8px;
      box-shadow: 0 4px 12px rgba(0, 0, 0, 0.25);
      animation: pwaSlideDown 0.3s ease;
    }

    .pwa-icon-spin {
      animation: pulse 1.5s infinite;
      flex-shrink: 0;
    }

    /* Update Card */
    .pwa-update-card {
      position: fixed;
      bottom: 24px;
      right: 24px;
      z-index: 9999;
      max-width: 340px;
      background: rgba(14, 22, 48, 0.96);
      color: #fff;
      padding: 14px 18px;
      border-radius: 12px;
      border: 1px solid rgba(255, 255, 255, 0.14);
      box-shadow: 0 16px 36px rgba(0, 0, 0, 0.45);
      backdrop-filter: blur(12px);
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 16px;
      animation: pwaSlideUp 0.3s ease;
    }

    .pwa-update-info {
      display: flex;
      align-items: center;
      gap: 12px;
    }

    .pwa-update-badge {
      width: 32px;
      height: 32px;
      border-radius: 8px;
      background: rgba(56, 96, 168, 0.3);
      border: 1px solid rgba(56, 96, 168, 0.5);
      color: #9BAFD0;
      display: flex;
      align-items: center;
      justify-content: center;
      flex-shrink: 0;
    }

    .pwa-title {
      font-size: 12px;
      font-weight: 700;
      color: #fff;
      line-height: 1.2;
    }

    .pwa-desc {
      font-size: 11px;
      color: #9BAFD0;
      line-height: 1.2;
      margin-top: 2px;
    }

    .pwa-btn-primary {
      background: #3860A8;
      color: #fff;
      border: none;
      padding: 7px 14px;
      font-size: 11px;
      font-weight: 700;
      border-radius: 6px;
      cursor: pointer;
      white-space: nowrap;
      transition: background 0.2s;

      &:hover {
        background: #2C4E8C;
      }
    }

    /* Install Card (Top-Right Docked Toast — never overlaps sidebar or form actions) */
    .pwa-install-card {
      position: fixed;
      top: 72px;
      right: 20px;
      z-index: 9999;
      max-width: 360px;
      background: rgba(14, 22, 48, 0.96);
      color: #fff;
      padding: 12px 16px;
      border-radius: 14px;
      border: 1px solid rgba(255, 255, 255, 0.14);
      box-shadow: 0 16px 36px rgba(0, 0, 0, 0.5);
      backdrop-filter: blur(14px);
      display: flex;
      align-items: center;
      gap: 12px;
      animation: pwaSlideUp 0.35s cubic-bezier(0.16, 1, 0.3, 1);
    }

    .pwa-app-icon {
      width: 42px;
      height: 42px;
      border-radius: 10px;
      border: 1px solid rgba(255, 255, 255, 0.12);
      object-fit: cover;
      flex-shrink: 0;
      background: #16224A;
      box-shadow: 0 4px 10px rgba(0, 0, 0, 0.3);
    }

    .pwa-install-body {
      flex: 1;
      min-width: 0;
    }

    .pwa-install-title {
      font-size: 13px;
      font-weight: 700;
      color: #fff;
      line-height: 1.2;
    }

    .pwa-install-sub {
      font-size: 11px;
      color: #9BAFD0;
      line-height: 1.3;
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
      margin-top: 2px;
    }

    .pwa-install-actions {
      display: flex;
      align-items: center;
      gap: 8px;
      flex-shrink: 0;
    }

    .pwa-btn-install {
      background: #F8C040;
      color: #101A3A;
      border: none;
      padding: 7px 14px;
      font-size: 11.5px;
      font-weight: 800;
      letter-spacing: 0.04em;
      border-radius: 6px;
      cursor: pointer;
      white-space: nowrap;
      transition: background 0.2s, transform 0.15s;

      &:hover {
        background: #fff;
        transform: translateY(-1px);
      }
    }

    .pwa-btn-dismiss {
      background: transparent;
      border: none;
      color: #9BAFD0;
      cursor: pointer;
      padding: 6px;
      border-radius: 6px;
      display: flex;
      align-items: center;
      justify-content: center;
      transition: color 0.2s, background 0.2s;

      &:hover {
        color: #fff;
        background: rgba(255, 255, 255, 0.08);
      }
    }

    @keyframes pwaSlideUp {
      from {
        opacity: 0;
        transform: translateY(20px);
      }
      to {
        opacity: 1;
        transform: translateY(0);
      }
    }

    @keyframes pwaSlideDown {
      from {
        opacity: 0;
        transform: translateY(-100%);
      }
      to {
        opacity: 1;
        transform: translateY(0);
      }
    }

    @keyframes pulse {
      0%, 100% { opacity: 1; }
      50% { opacity: 0.5; }
    }

    @media (max-width: 480px) {
      .pwa-install-card {
        left: 12px;
        right: 12px;
        bottom: 16px;
        max-width: none;
      }
    }
  `]
})
export class PwaBannerComponent {
  readonly pwa = inject(PwaService);
}

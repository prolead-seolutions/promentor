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
      <div class="fixed top-0 left-0 right-0 z-50 bg-amber-500/95 text-slate-950 px-4 py-2 text-xs font-semibold flex items-center justify-center gap-2 shadow-md backdrop-blur-sm transition-all duration-300">
        <svg class="w-4 h-4 animate-pulse" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M18.364 5.636a9 9 0 010 12.728m0 0l-2.829-2.829m2.829 2.829L21 21M15.536 8.464a5 5 0 010 7.072m0 0l-2.829-2.829m-4.243 4.243a5 5 0 01-1.414-3.536m0 0A5 5 0 018.464 8.464m0 0L3 3" />
        </svg>
        <span>You are currently browsing offline. Cached mentorship resources and sessions remain available.</span>
      </div>
    }

    <!-- New Version Update Pill -->
    @if (pwa.updateAvailable()) {
      <div class="fixed bottom-20 sm:bottom-6 right-6 z-50 max-w-sm bg-slate-900/95 text-white p-4 rounded-xl border border-indigo-500/40 shadow-2xl backdrop-blur-md flex items-center justify-between gap-4 animate-in fade-in slide-in-from-bottom-4 duration-300">
        <div class="flex items-center gap-3">
          <div class="w-8 h-8 rounded-lg bg-indigo-600/30 border border-indigo-500/50 flex items-center justify-center text-indigo-400">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
            </svg>
          </div>
          <div>
            <div class="text-xs font-bold text-white">App Update Ready</div>
            <div class="text-[11px] text-slate-400">New features and improvements loaded.</div>
          </div>
        </div>
        <button
          (click)="pwa.applyUpdate()"
          class="px-3 py-1.5 bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-semibold rounded-lg shadow-sm transition-colors whitespace-nowrap">
          Reload
        </button>
      </div>
    }

    <!-- 1-Click PWA Install Prompt Banner -->
    @if (pwa.canInstall()) {
      <div class="fixed bottom-6 left-6 z-50 max-w-sm bg-slate-950/95 text-white p-4 rounded-2xl border border-white/10 shadow-2xl backdrop-blur-md flex items-center gap-3.5 animate-in fade-in slide-in-from-bottom-4 duration-300">
        <img src="/icons/icon-192x192.png" alt="ProMentor App Icon" class="w-10 h-10 rounded-xl shadow-inner border border-white/10 flex-shrink-0" />
        <div class="flex-1 min-w-0">
          <div class="text-xs font-bold text-white tracking-tight">Install ProMentor</div>
          <div class="text-[11px] text-slate-400 leading-tight truncate">Fast launch, offline prep & notifications</div>
        </div>
        <div class="flex items-center gap-2 flex-shrink-0">
          <button
            (click)="pwa.promptInstall()"
            class="px-3 py-1.5 bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-semibold rounded-lg shadow-sm transition-all hover:scale-105 active:scale-95">
            Install
          </button>
          <button
            (click)="pwa.dismissInstall()"
            aria-label="Dismiss install prompt"
            class="p-1.5 text-slate-400 hover:text-white rounded-lg hover:bg-white/5 transition-colors">
            <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>
      </div>
    }
  `
})
export class PwaBannerComponent {
  readonly pwa = inject(PwaService);
}

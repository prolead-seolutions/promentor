import { Component, inject, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { LEGAL_TERMS_VERSION } from '@core/config/legal.config';
import { PLATFORM_PRICING_CONFIG } from '@core/config/platform-pricing.config';

@Component({
  selector: 'app-legal',
  standalone: true,
  imports: [CommonModule, RouterLink],
  template: `
    <section class="wrap" style="max-width:820px;margin:0 auto;padding:88px 20px;line-height:1.7;color:#cbd5e1">
      <div class="pill pill-gold" style="display:inline-block;margin-bottom:14px">
        LEGAL · VERSION {{ termsVersion }} · EFFECTIVE DECEMBER 15, 2026
      </div>
      @if (docType() === 'privacy') {
        <h1 style="margin:0 0 18px;font-size:2.25rem;line-height:1.15;color:#ffffff">Privacy Policy</h1>
        <p style="color:#cbd5e1">ProMentor ("we", "our") respects your privacy. This policy explains what personal data we collect, how we use it, and your rights.</p>
        <h2 style="margin:28px 0 10px;font-size:1.35rem;color:#ffffff">1. Data We Collect</h2>
        <p style="color:#cbd5e1">Account details (name, work email, role, timezone), profile details, mentor verification documents, session bookings, and payment metadata processed via Stripe (we never store full card numbers).</p>
        <h2 style="margin:28px 0 10px;font-size:1.35rem;color:#ffffff">2. How We Use Data</h2>
        <p style="color:#cbd5e1">To authenticate your session securely via HttpOnly cookies, match mentees with verified mentors, facilitate live video sessions, and issue verified certificates when earned.</p>
        <h2 style="margin:28px 0 10px;font-size:1.35rem;color:#ffffff">3. Retention &amp; Rights</h2>
        <p style="color:#cbd5e1">Identity verification documents uploaded during mentor onboarding are stored in an access-controlled private store, accessed strictly via short-lived signed reviewer links with per-read audit logging, quarantined and purged within thirty days if an application is rejected, and retained only for active compliance verification on approved mentor accounts. You may export or request deletion of your account data at any time from your profile settings or by contacting <a href="mailto:support@getpromentor.com" style="color:#F8C040">support@getpromentor.com</a>.</p>
        <p style="margin-top:32px"><a routerLink="/terms" style="color:#F8C040;font-weight:600">Read Terms of Service &rarr;</a></p>
      } @else {
        <h1 style="margin:0 0 18px;font-size:2.25rem;line-height:1.15;color:#ffffff">Terms of Service</h1>
        <p style="color:#cbd5e1">By creating an account or booking a session on ProMentor, you agree to these Terms of Service ({{ termsVersion }}).</p>
        <h2 style="margin:28px 0 10px;font-size:1.35rem;color:#ffffff">1. Platform Role &amp; Transaction Split</h2>
        <p style="color:#cbd5e1">ProMentor connects mentees with independent verified mentors. {{ pricing.subscriptionStory }}</p>
        <h2 style="margin:28px 0 10px;font-size:1.35rem;color:#ffffff">2. Cancellations &amp; Satisfaction Guarantee</h2>
        <p style="color:#cbd5e1">Sessions may be rescheduled or cancelled free of charge up to 24 hours prior to start time. {{ pricing.guaranteeFaqAnswer }}</p>
        <h2 style="margin:28px 0 10px;font-size:1.35rem;color:#ffffff">3. Acceptable Use</h2>
        <p style="color:#cbd5e1">Users must provide accurate identity information, respect session confidentiality, and refrain from sharing unauthorized access links.</p>
        <p style="margin-top:32px"><a routerLink="/privacy" style="color:#F8C040;font-weight:600">Read Privacy Policy &rarr;</a></p>
      }
    </section>
  `
})
export class LegalComponent {
  private readonly route = inject(ActivatedRoute);
  readonly pricing = PLATFORM_PRICING_CONFIG;
  readonly termsVersion = LEGAL_TERMS_VERSION;
  readonly docType = computed<'terms' | 'privacy'>(() => {
    const path = this.route.snapshot.routeConfig?.path || '';
    return path.includes('privacy') ? 'privacy' : 'terms';
  });
}

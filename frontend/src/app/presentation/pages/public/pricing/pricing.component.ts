import { Component, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';

interface PricingTier {
  name: string;
  badge?: string;
  badgeClass?: string;
  price: string;
  period: string;
  tagline: string;
  features: string[];
  ctaText: string;
  ctaLink: string;
  popular?: boolean;
}

interface FaqItem {
  q: string;
  a: string;
  open: boolean;
}

@Component({
  selector: 'app-pricing',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './pricing.component.html',
  styleUrl: './pricing.component.scss'
})
export class PricingComponent {
  billingPeriod = signal<'monthly' | 'annual'>('annual');
  copiedTemplate = signal<boolean>(false);

  readonly tiers: PricingTier[] = [
    {
      name: '1:1 Live Deep-Dives',
      price: '$120 - $280',
      period: 'per session',
      tagline: 'Direct, focused strategy calls with vetted engineering directors and staff architects.',
      features: [
        '45 or 60-minute private video studio session',
        'Pre-session questionnaire & targeted agenda',
        'Live Pushback Simulator & promo case drills',
        'Private recording & key takeaways saved to roadmap',
        '100% money-back satisfaction guarantee'
      ],
      ctaText: 'Browse Mentors & Book',
      ctaLink: '/mentors',
      popular: false
    },
    {
      name: 'Async RFC & Code Teardowns',
      badge: 'MOST POPULAR FOR ICS',
      badgeClass: 'pill-gold',
      price: '$49 - $99',
      period: 'per review',
      tagline: 'Deep technical and architectural scrutiny on written artifacts without scheduling friction.',
      features: [
        'Guaranteed 48-hour business turnaround',
        '10-15 minute Loom/video commentary walkthrough',
        'Line-by-line annotated feedback on architecture & edge cases',
        'Executive clarity recommendations for non-technical sponsors',
        'Unlimited follow-up clarifying questions'
      ],
      ctaText: 'Request a Teardown',
      ctaLink: '/member/async-reviews',
      popular: true
    },
    {
      name: 'Pro Accelerator Membership',
      badge: 'MAXIMUM VELOCITY',
      badgeClass: 'pill-blue',
      price: '$24',
      period: 'per month, billed annually',
      tagline: 'Comprehensive suite for engineers preparing for their Staff+ or Director transition within 6–12 months.',
      features: [
        'Unlimited AI Rehearsal Coach (Pushback Simulator, RFC reviews)',
        '15% discount on all 1:1 sessions and masterclasses',
        'Full access to Career Roadmap & Kanban Deliverable Tracker',
        'Priority booking access with high-demand mentors',
        'Quarterly invitation to Executive Peer Roundtables'
      ],
      ctaText: 'Start 14-Day Free Trial',
      ctaLink: '/signup',
      popular: false
    }
  ];

  readonly faqs = signal<FaqItem[]>([
    {
      q: 'Can I expense ProMentor sessions with my company’s L&D stipend?',
      a: 'Yes! Over 82% of our members expense their 1:1 sessions, async teardowns, and memberships using their annual employer education or L&D budget. After every session, you receive an itemized PDF invoice detailing the technical competencies covered.',
      open: true
    },
    {
      q: 'When am I charged for a 1:1 session?',
      a: 'Your payment card is authorized when you book, but you are not charged until the mentorship session is successfully completed. If your mentor cannot attend or needs to reschedule, you are never charged.',
      open: false
    },
    {
      q: 'What is the 100% Satisfaction Guarantee?',
      a: 'If your session doesn’t deliver high-leverage clarity or actionable progress on your goal, email us within 48 hours and we will rematch you with another vetted mentor or refund 100% of your fee.',
      open: false
    },
    {
      q: 'What is the cancellation and rescheduling policy?',
      a: 'You can reschedule any session for free up to 24 hours prior to the scheduled start time. Cancellations with less than 24 hours notice may incur a 50% fee to compensate the mentor for reserved studio time.',
      open: false
    },
    {
      q: 'Do you offer team packages for engineering organizations?',
      a: 'Yes, we partner with engineering VP and Director teams to sponsor Staff+ transitions for their senior ICs with pooled session credits and centralized invoicing. Contact us at hello@promentor.com for custom arrangements.',
      open: false
    }
  ]);

  toggleFaq(index: number): void {
    this.faqs.update(list =>
      list.map((item, i) => (i === index ? { ...item, open: !item.open } : item))
    );
  }

  copyReimbursementTemplate(): void {
    const text = `Subject: L&D Budget Request: Technical Mentorship & Architecture Reviews via ProMentor

Hi [Manager Name],

I would like to use a portion of my annual professional development / L&D budget ($300–$500) to work with a vetted Staff/Director-level mentor on ProMentor (promentor.com).

My specific goal is to accelerate our team deliverables and develop my Staff-level competencies in:
- System Architecture & distributed RFC reviews (e.g. cache invalidation, latency benchmarks)
- Executive communication and alignment on technical risk
- Preparing high-leverage architectural deliverables for our upcoming quarter

Each session includes a targeted agenda, private recording, and concrete action deliverables. Itemized business receipts are provided for immediate expense submission.

Please let me know if this sounds good to proceed with expensing through our education benefit.

Best regards,
[Your Name]`;

    navigator.clipboard.writeText(text).then(() => {
      this.copiedTemplate.set(true);
      setTimeout(() => this.copiedTemplate.set(false), 3000);
    });
  }
}

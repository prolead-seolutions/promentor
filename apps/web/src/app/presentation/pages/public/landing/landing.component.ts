import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { CmsService } from '../../../../core/infrastructure/services/cms.service';
import { PageSection } from '../../../../core/domain/models/cms.model';
import { MentorRepository } from '../../../../core/domain/repositories/mentor.repository';
import { Mentor } from '../../../../core/domain/models/mentor.model';
import { PLATFORM_PRICING_CONFIG } from '../../../../core/config/platform-pricing.config';
import { catchError, of } from 'rxjs';

export interface FaqItem {
  question: string;
  answer: string;
  open: boolean;
}

export interface StatItem {
  number: string;
  label: string;
}

export interface StepItem {
  num: string;
  title: string;
  desc: string;
}

export interface TestimonialItem {
  quote: string;
  author: string;
  role: string;
  avatar?: string;
}

@Component({
  selector: 'app-landing',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './landing.component.html',
  styleUrl: './landing.component.scss'
})
export class LandingComponent implements OnInit {
  private readonly cms = inject(CmsService);
  private readonly mentorRepo = inject(MentorRepository);

  readonly pricing = PLATFORM_PRICING_CONFIG;
  readonly featuredMentors = signal<Mentor[]>([]);
  readonly mentorsLoaded = signal<boolean>(false);

  readonly revealed = signal<boolean>(false);
  readonly sections = signal<Record<string, PageSection>>(this.cms.getDefaultSections('landing'));

  readonly faqs = signal<FaqItem[]>([
    {
      question: 'How are mentors vetted?',
      answer:
        'Every mentor is identity-verified and reference-checked, with confirmed executive and operator track records. We accept only about 1 in 4 applicants — rigorous curation is the entire point.',
      open: false
    },
    {
      question: 'How does matching work — and is it fair?',
      answer:
        'You tell us your goal and timeline; our algorithm surfaces best-fit mentors and explicitly shows you the match reasoning. We deliberately exclude personal attributes unrelated to your professional growth. Fair by design, transparent by default.',
      open: false
    },
    {
      question: 'Is there a monthly subscription?',
      answer:
        'No. Never. You pay per 1:1 session or buy a masterclass once for lifetime access. There are zero recurring subscription traps.',
      open: false
    },
    {
      question: 'What if my mentor is not the right fit?',
      answer:
        'You will rarely be surprised because you review the dossier and fit breakdown before booking. If any session falls short of expectations, our Stripe Escrow holds the fee and our team will make it right with a full credit or refund.',
      open: false
    },
    {
      question: 'Can I cancel or reschedule a session?',
      answer:
        'Yes. You can reschedule or cancel free of charge up to 24 hours prior to your scheduled session with a full automatic refund.',
      open: false
    },
    {
      question: 'Is my company information and notes private?',
      answer:
        'Your goals, session notes, and career roadmap are strictly private to you. Mentors only see the challenge description and prework items you explicitly choose to share.',
      open: false
    }
  ]);

  // Dynamic parsed payloads
  readonly heroContent = computed(() => {
    return this.cms.parseJson<{
      highlight?: string;
      primary_cta_text?: string;
      primary_cta_link?: string;
      secondary_cta_text?: string;
      secondary_cta_link?: string;
      badges?: string[];
    }>(this.sections()['hero']?.content_json, {
      highlight: "made it.",
      primary_cta_text: 'Find my mentor',
      primary_cta_link: '/mentee/discovery',
      secondary_cta_text: 'Explore masterclasses',
      secondary_cta_link: '/masterclasses',
      badges: ['4.9/5 Average Rating', '100% Verified Staff+ Mentors', '45-min Structured Sessions']
    });
  });

  readonly marqueeItems = computed<string[]>(() => {
    const parsed = this.cms.parseJson<{ items?: string[] }>(this.sections()['marquee']?.content_json, {
      items: [
        'Product leadership',
        'Engineering management',
        'Fundraising & Pitch',
        'Design direction',
        'Go-to-market',
        'Executive presence',
        'Career transitions',
        'Zero-to-one building'
      ]
    });
    return parsed?.items && parsed.items.length > 0
      ? parsed.items
      : [
          'Product leadership',
          'Engineering management',
          'Fundraising & Pitch',
          'Design direction',
          'Go-to-market',
          'Executive presence',
          'Career transitions',
          'Zero-to-one building'
        ];
  });

  readonly statsList = computed<StatItem[]>(() => {
    const parsed = this.cms.parseJson<{ stats?: StatItem[] }>(this.sections()['stats']?.content_json, {
      stats: [
        { number: '85%', label: 'Direct mentor payout' },
        { number: '100%', label: 'Identity-vetted mentors' },
        { number: '45 min', label: 'Structured 1:1 sessions' },
        { number: '$0/mo', label: 'Platform subscription fee' }
      ]
    });
    return parsed?.stats && parsed.stats.length > 0
      ? parsed.stats
      : [
          { number: '85%', label: 'Direct mentor payout' },
          { number: '100%', label: 'Identity-vetted mentors' },
          { number: '45 min', label: 'Structured 1:1 sessions' },
          { number: '$0/mo', label: 'Platform subscription fee' }
        ];
  });

  readonly howSteps = computed<StepItem[]>(() => {
    const parsed = this.cms.parseJson<{ steps?: StepItem[] }>(this.sections()['how']?.content_json, {
      steps: [
        { num: '01', title: "Tell us where you're headed", desc: "Share your goal, your role, and the real challenge you're facing right now. Takes two minutes." },
        { num: '02', title: 'Get matched — and see why', desc: 'Our matching shows you best-fit mentors and explains reasoning — goal alignment, relevant experience, availability.' },
        { num: '03', title: 'Meet, and make your move', desc: 'Book a session, meet over video, and leave with a clear next step. No charge until you confirm.' }
      ]
    });
    return parsed?.steps && parsed.steps.length > 0 ? parsed.steps : [];
  });

  readonly testimonials = computed<TestimonialItem[]>(() => {
    const parsed = this.cms.parseJson<{ items?: TestimonialItem[] }>(this.sections()['testimonials']?.content_json, {
      items: [
        {
          quote: 'I booked one session with Maya to prep for a promotion conversation. I walked in with a plan instead of nerves — and was approved for Director within 30 days.',
          author: 'Jordan M.',
          role: 'Product Lead, Linear Labs',
          avatar: '/images/avatars/phA.jpg'
        },
        {
          quote: 'The match explanation sold me. I could see exactly why this mentor fit, so I actually trusted the first session.',
          author: 'Priya R.',
          role: 'Engineering Manager, Vercel alumni',
          avatar: '/images/avatars/ph4.jpg'
        },
        {
          quote: 'I took a masterclass on a Tuesday night and used the template in a client pitch on Thursday. Then I booked the instructor for a 1:1.',
          author: 'Diego L.',
          role: 'Consultant & Startup Founder',
          avatar: '/images/avatars/ph5.jpg'
        }
      ]
    });
    return parsed?.items && parsed.items.length > 0 ? parsed.items : [];
  });

  readonly finalContent = computed(() => {
    return this.cms.parseJson<{
      primary_cta_text?: string;
      primary_cta_link?: string;
      secondary_cta_text?: string;
      secondary_cta_link?: string;
    }>(this.sections()['final']?.content_json, {
      primary_cta_text: 'Find my mentor',
      primary_cta_link: '/mentee/discovery',
      secondary_cta_text: 'Explore masterclasses',
      secondary_cta_link: '/masterclasses'
    });
  });

  ngOnInit(): void {
    this.loadCms();
    this.mentorRepo.getFeaturedMentors().pipe(catchError(() => of([]))).subscribe(list => {
      if (list && list.length > 0) {
        this.featuredMentors.set(list.slice(0, 3));
        this.mentorsLoaded.set(true);
      } else {
        this.mentorRepo.searchMentors().pipe(catchError(() => of([]))).subscribe(all => {
          this.featuredMentors.set((all || []).slice(0, 3));
          this.mentorsLoaded.set(true);
        });
      }
    });

    // Entrance choreography
    setTimeout(() => {
      this.revealed.set(true);
      this.staggerTiles();
    }, 50);
  }

  loadCms(): void {
    this.cms.getSections('landing').subscribe({
      next: (data) => {
        if (data && Object.keys(data).length > 0) {
          this.sections.set(data);
          // If CMS has custom FAQ items in landing
          const faqParsed = this.cms.parseJson<{ faqs?: FaqItem[] }>(data['faq']?.content_json, null as any);
          if (faqParsed && faqParsed.faqs && faqParsed.faqs.length > 0) {
            this.faqs.set(faqParsed.faqs.map(f => ({ ...f, open: false })));
          }
        }
      },
      error: (err) => console.warn('Could not load landing CMS sections:', err)
    });
  }

  private staggerTiles(): void {
    if (typeof document === 'undefined') return;
    const tiles = document.querySelectorAll('.hero .tile');
    tiles.forEach((t, i) => {
      (t as HTMLElement).style.transitionDelay = `${0.32 + i * 0.055}s`;
    });
    setTimeout(() => {
      tiles.forEach((t) => {
        (t as HTMLElement).style.transitionDelay = '0s';
      });
    }, 1800);
  }

  onMosaicMove(event: MouseEvent): void {
    const target = event.currentTarget as HTMLElement;
    if (!target) return;
    const rect = target.getBoundingClientRect();
    const x = ((event.clientX - rect.left) / rect.width - 0.5) * 2;
    const y = ((event.clientY - rect.top) / rect.height - 0.5) * 2;
    const tiles = target.querySelectorAll('.tile');
    tiles.forEach((tile) => {
      const depth = parseFloat((tile as HTMLElement).dataset['depth'] || '0.6');
      const inner = tile.querySelector('.tile-inner') as HTMLElement;
      if (inner) {
        inner.style.transform = `translate3d(${x * depth * 14}px, ${y * depth * 14}px, 0)`;
      }
    });
  }

  onMosaicLeave(): void {
    if (typeof document === 'undefined') return;
    const inners = document.querySelectorAll('.hero .tile .tile-inner');
    inners.forEach((inner) => {
      (inner as HTMLElement).style.transform = '';
    });
  }

  onMagnetMove(event: MouseEvent): void {
    const el = event.currentTarget as HTMLElement;
    const r = el.getBoundingClientRect();
    const x = (event.clientX - (r.left + r.width / 2)) * 0.18;
    const y = (event.clientY - (r.top + r.height / 2)) * 0.3;
    el.style.transform = `translate(${x}px, ${y - 2}px)`;
  }

  onMagnetLeave(event: MouseEvent): void {
    const el = event.currentTarget as HTMLElement;
    el.style.transform = '';
  }

  toggleFaq(index: number): void {
    this.faqs.update((current) =>
      current.map((item, i) => (i === index ? { ...item, open: !item.open } : item))
    );
  }
}

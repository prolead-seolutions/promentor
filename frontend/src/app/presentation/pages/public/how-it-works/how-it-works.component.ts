import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { CmsService } from '../../../../core/infrastructure/services/cms.service';
import { PageSection } from '../../../../core/domain/models/cms.model';

export interface StepItem {
  num: string;
  tag?: string;
  title: string;
  subtitle?: string;
  desc?: string;
  points?: string[];
  artifactName?: string;
  artifactDesc?: string;
}

export interface FaqItem {
  q: string;
  a: string;
  open: boolean;
}

export interface ComparisonRow {
  dimension?: string;
  adhoc?: string;
  coaching?: string;
  promentor?: string;
  feature?: string;
  courses?: string;
}

@Component({
  selector: 'app-how-it-works',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './how-it-works.component.html',
  styleUrl: './how-it-works.component.scss'
})
export class HowItWorksComponent implements OnInit {
  private readonly cms = inject(CmsService);

  readonly audienceTab = signal<'mentees' | 'mentors'>('mentees');
  readonly sections = signal<Record<string, PageSection>>(this.cms.getDefaultSections('how-it-works'));

  readonly heroContent = computed(() => {
    return this.cms.parseJson<{
      primary_cta_text?: string;
      primary_cta_link?: string;
      secondary_cta_text?: string;
      secondary_cta_link?: string;
      badges?: string[];
    }>(this.sections()['hero']?.content_json, {
      primary_cta_text: 'Browse vetted mentors',
      primary_cta_link: '/mentors',
      secondary_cta_text: 'View transparent pricing',
      secondary_cta_link: '/pricing'
    });
  });

  readonly tabLabels = computed(() => {
    return this.cms.parseJson<{
      mentee_label?: string;
      mentor_label?: string;
    }>(this.sections()['tabs']?.content_json, {
      mentee_label: 'For Engineers & Mentees',
      mentor_label: 'For Senior Leaders & Mentors'
    });
  });

  readonly steps = computed<StepItem[]>(() => {
    const parsed = this.cms.parseJson<{ steps?: StepItem[] }>(this.sections()['steps']?.content_json, {
      steps: [
        {
          num: '01',
          tag: 'PRECISION SELECTION',
          title: 'Define your ambition, get precision matched',
          subtitle: 'Skip generic coffee chats. We analyze your technical domain, current band, and targeted role to match you with leaders who have personally made that exact transition.',
          points: [
            'Staff+ and Principal Architect transitions',
            'Senior Engineer to Engineering Director tracks',
            'Hypergrowth scaling & distributed systems strategy',
            'Navigating skip-level politics & executive visibility'
          ],
          artifactName: 'Career Gap Diagnosis',
          artifactDesc: 'Pre-session gap analysis comparing your current scope against industry Director benchmarks.'
        },
        {
          num: '02',
          tag: 'EXECUTIVE REHEARSAL',
          title: 'Run 1:1 live strategy sessions with your mentor',
          subtitle: '45 or 60 minutes inside a private, high-definition video studio equipped with real-time shared agenda, live code & RFC scratchpads, and session notes.',
          points: [
            'Pushback simulation with a mock VP or Director',
            'Hard questions drilled until your answers are bulletproof',
            'Concrete adjustments to your promotion pitch or RFC',
            'Private recording & key takeaways saved to your roadmap'
          ],
          artifactName: 'The Live Rehearsal Deck',
          artifactDesc: 'Mentor drills counter-arguments to your architecture decision before your executive review.'
        },
        {
          num: '03',
          tag: 'ASYNC TEARDOWNS',
          title: 'Get async architectural & code teardowns within 48h',
          subtitle: 'No need to coordinate calendars when you need fast, deep scrutiny on written artifacts. Drop a GitHub PR, System Architecture diagram, or 1-page Director case.',
          points: [
            '10-15 minute Loom/video commentary walking through your doc',
            'Line-by-line annotated feedback on architectural trade-offs',
            'Executive clarity suggestions for non-technical stakeholders',
            'Guaranteed turnaround within 48 business hours'
          ],
          artifactName: 'RFC Teardown Video + Notes',
          artifactDesc: 'Deep-dive review on cache invalidation strategy with exact comments on edge cases.'
        },
        {
          num: '04',
          tag: 'OUTCOME SPRINT',
          title: 'Build undeniable proof and unlock the role',
          subtitle: 'Every session produces concrete deliverables that feed directly into your career Kanban board and promotion packet.',
          points: [
            'Kanban action sprint tracker linked directly to your goals',
            'Roadmap milestones unlocked as deliverables are verified',
            'Rehearse challenging conversations with AI Coach between sessions',
            'Step into your new title with total confidence'
          ],
          artifactName: 'Director Promotion Packet',
          artifactDesc: 'All verified milestones, architectural wins, and sponsor alignments packaged for review.'
        }
      ]
    });
    return parsed?.steps && parsed.steps.length > 0 ? parsed.steps : [];
  });

  readonly comparisons = computed<ComparisonRow[]>(() => {
    const parsed = this.cms.parseJson<{ comparisons?: ComparisonRow[] }>(this.sections()['compare']?.content_json, {
      comparisons: [
        {
          dimension: 'Domain Expertise',
          adhoc: 'Hit or miss; mostly pleasantries',
          coaching: 'Generic leadership, no technical depth',
          promentor: 'Vetted Staff+ & Directors with verified tech track records'
        },
        {
          dimension: 'Actionable Deliverables',
          adhoc: 'None (just talk)',
          coaching: 'Generic goal worksheets',
          promentor: 'Real RFC reviews, 1-page Director cases, action sprints'
        },
        {
          dimension: 'Async Technical Teardowns',
          adhoc: 'Unavailable',
          coaching: 'Cannot review code or architectures',
          promentor: '48h turnaround video teardowns for RFCs & PRs'
        },
        {
          dimension: 'Risk & Guarantee',
          adhoc: 'High time wasted',
          coaching: 'Expensive retainer ($3k - $8k/mo)',
          promentor: 'Pay-as-you-go + 100% satisfaction money-back guarantee'
        }
      ]
    });
    return parsed?.comparisons && parsed.comparisons.length > 0 ? parsed.comparisons : [];
  });

  readonly faqs = signal<FaqItem[]>([
    {
      q: 'How does session booking and payment work?',
      a: 'You choose a vetted mentor, pick an available slot that works for your timezone, and confirm. Your card is authorized through Stripe, but you are never charged until your session is completed and verified.',
      open: true
    },
    {
      q: 'What is the 100% Satisfaction Guarantee?',
      a: 'If your first 1:1 mentorship session does not provide actionable, tangible clarity for your career or technical challenge, let us know within 48 hours and we will rematch you with another mentor or issue a 100% full refund.',
      open: false
    },
    {
      q: 'Can my company pay for this using my L&D budget?',
      a: 'Yes! Over 80% of our members expense ProMentor sessions through their employer’s annual Learning & Development or education stipend. We provide itemized receipts and a pre-written reimbursement request letter for your manager.',
      open: false
    },
    {
      q: 'How are ProMentor mentors selected and vetted?',
      a: 'We accept fewer than 3% of mentor applicants. Every mentor is verified for their past and current roles at leading technology companies (Netflix, Stripe, Google, Uber, Datadog), verified through LinkedIn and peer reviews, and interviewed for coaching ability.',
      open: false
    },
    {
      q: 'Can I do async teardowns instead of live calls?',
      a: 'Absolutely. If you have an RFC, architecture design document, pull request, or promotion packet that needs written and video feedback, you can submit an Async Teardown with a guaranteed 48-hour turnaround.',
      open: false
    }
  ]);

  readonly ctaContent = computed(() => {
    return this.cms.parseJson<{
      cta_text?: string;
      cta_link?: string;
      primary_cta_text?: string;
      primary_cta_link?: string;
      secondary_cta_text?: string;
      secondary_cta_link?: string;
      secondary_text?: string;
      secondary_link?: string;
    }>(this.sections()['cta']?.content_json, {
      primary_cta_text: 'Browse vetted mentors',
      primary_cta_link: '/mentors',
      secondary_cta_text: 'Explore Masterclasses',
      secondary_cta_link: '/masterclasses'
    });
  });

  ngOnInit(): void {
    this.loadCms();
  }

  loadCms(): void {
    this.cms.getSections('how-it-works').subscribe({
      next: (data) => {
        if (data && Object.keys(data).length > 0) {
          this.sections.set(data);
          const parsedFaq = this.cms.parseJson<{ faqs?: FaqItem[] }>(data['faq']?.content_json, null as any);
          if (parsedFaq && parsedFaq.faqs && parsedFaq.faqs.length > 0) {
            this.faqs.set(parsedFaq.faqs.map((f, i) => ({ ...f, open: i === 0 })));
          }
        }
      },
      error: (err) => console.warn('Could not load how-it-works CMS sections:', err)
    });
  }

  toggleFaq(index: number): void {
    this.faqs.update(list =>
      list.map((item, i) => (i === index ? { ...item, open: !item.open } : item))
    );
  }
}

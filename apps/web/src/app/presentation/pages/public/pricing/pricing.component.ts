import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { CmsService } from '../../../../core/infrastructure/services/cms.service';
import { AuthRepository } from '../../../../core/domain/repositories/auth.repository';
import { PaymentRepository } from '../../../../core/domain/repositories/payment.repository';
import { PageSection } from '../../../../core/domain/models/cms.model';
import { SubscriptionPlanItem } from '../../../../core/domain/models/payment.model';

export interface PricingTier {
  id: string;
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

export interface ComparisonFeature {
  category: string;
  name: string;
  tooltip?: string;
  tier1: boolean | string; // 1:1 Live
  tier2: boolean | string; // Async RFC
  tier3: boolean | string; // Pro Accelerator
  tier4: boolean | string; // Teams & Enterprise
}

export interface FaqItem {
  q: string;
  a: string;
  open: boolean;
}

export type RoleTransition = 'staff' | 'principal' | 'director';

@Component({
  selector: 'app-pricing',
  standalone: true,
  imports: [CommonModule, RouterLink, FormsModule],
  templateUrl: './pricing.component.html',
  styleUrl: './pricing.component.scss'
})
export class PricingComponent implements OnInit {
  private readonly cms = inject(CmsService);
  readonly authRepo = inject(AuthRepository);
  private readonly paymentRepo = inject(PaymentRepository);

  readonly sections = signal<Record<string, PageSection>>(this.cms.getDefaultSections('pricing'));
  readonly livePlans = signal<SubscriptionPlanItem[]>([]);

  // 1. Billing Frequency Toggle
  readonly billingPeriod = signal<'monthly' | 'annual'>('annual');

  // 2. Interactive ROI & Payback Calculator Signals
  readonly selectedRole = signal<RoleTransition>('staff');
  readonly salaryBump = signal<number>(48000);
  readonly plannedSessions = signal<number>(4);
  readonly avgSessionRate = 160;

  readonly roleConfigs = {
    staff: { label: 'Senior → Staff', defaultBump: 48000, minBump: 25000, maxBump: 70000, step: 2500 },
    principal: { label: 'Staff → Principal', defaultBump: 64000, minBump: 40000, maxBump: 95000, step: 5000 },
    director: { label: 'Lead / Principal → Director', defaultBump: 78000, minBump: 50000, maxBump: 125000, step: 5000 }
  };

  readonly totalInvestment = computed(() => this.plannedSessions() * this.avgSessionRate);

  readonly netFirstYearGain = computed(() => Math.max(0, this.salaryBump() - this.totalInvestment()));

  readonly paybackDays = computed(() => {
    const bump = this.salaryBump();
    if (bump <= 0) return 1;
    const days = (this.totalInvestment() / bump) * 365;
    return Math.max(1, Math.round(days * 10) / 10);
  });

  readonly roiMultiplier = computed(() => {
    const inv = this.totalInvestment();
    if (inv <= 0) return 0;
    return Math.round(this.salaryBump() / inv);
  });

  // 3. Feature Comparison Toggle
  readonly showComparison = signal<boolean>(true);

  // 4. Enterprise / Teams Modal
  readonly showTeamModal = signal<boolean>(false);
  readonly teamModalSubmitted = signal<boolean>(false);
  teamCompanyName = '';
  teamSize = '5 - 15 engineers';
  teamContactEmail = '';
  teamNotes = '';

  // 5. Employer Reimbursement Suite
  readonly activeReimburseTab = signal<'preapproval' | 'justification' | 'policy'>('preapproval');
  readonly copiedTemplate = signal<boolean>(false);

  // Dynamic Tiers
  readonly tiers = computed<PricingTier[]>(() => {
    const isAnnual = this.billingPeriod() === 'annual';
    const plansFromApi = this.livePlans();

    const baseTiers: PricingTier[] = [
      {
        id: 'live',
        name: '1:1 Live Deep-Dives',
        price: '$120 - $280',
        period: 'per session (set by mentor)',
        tagline: 'Direct, focused strategy calls with vetted engineering directors and staff architects.',
        features: [
          '45 or 60-minute private video studio session',
          'Pre-session questionnaire & targeted agenda',
          'Live Pushback Simulator & promo case drills',
          'Private studio recording & transcript takeaways',
          '100% money-back satisfaction guarantee'
        ],
        ctaText: 'Browse Mentors & Book',
        ctaLink: '/mentors',
        popular: false
      },
      {
        id: 'async',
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
        ctaLink: '/mentee/async-reviews',
        popular: true
      }
    ];

    if (plansFromApi.length > 0) {
      const targetInterval = isAnnual ? 'year' : 'month';
      const matchingPlans = plansFromApi.filter(p => p.interval === targetInterval);
      const displayPlans = matchingPlans.length > 0 ? matchingPlans : plansFromApi;
      displayPlans.forEach((plan) => {
        const priceDollars = (plan.amount_cents / 100).toFixed(0);
        baseTiers.push({
          id: plan.slug,
          name: plan.name,
          badge: plan.interval === 'year' ? 'ANNUAL PLAN' : 'MEMBERSHIP',
          badgeClass: 'pill-blue',
          price: `$${priceDollars}`,
          period: `per ${plan.interval}, billed ${plan.interval === 'year' ? 'annually' : 'monthly'}`,
          tagline: plan.description || 'Structured mentorship membership.',
          features: Array.isArray(plan.features) ? plan.features : [],
          ctaText: this.authRepo.getCurrentUser() ? `Upgrade to ${plan.name}` : 'Start Membership',
          ctaLink: this.authRepo.getCurrentUser()
            ? `/mentee/billing?action=upgrade&tier=${encodeURIComponent(plan.slug)}`
            : `/signup?plan=${encodeURIComponent(plan.slug)}&billing=${this.billingPeriod()}`,
          popular: false
        });
      });
      return baseTiers;
    }

    return baseTiers;
  });

  // Feature Comparison Matrix Rows
  readonly comparisonMatrix: ComparisonFeature[] = [
    {
      category: 'Mentorship & Studio',
      name: 'Private 1:1 Video Studio & Recordings',
      tier1: 'Per session',
      tier2: false,
      tier3: '15% Off all calls',
      tier4: 'Pooled credits'
    },
    {
      category: 'Mentorship & Studio',
      name: 'Pushback Simulator & Promotion Drills',
      tier1: true,
      tier2: false,
      tier3: 'Unlimited AI drills',
      tier4: 'Full access'
    },
    {
      category: 'Mentorship & Studio',
      name: 'Guaranteed 48-Hr Written Artifact Reviews',
      tier1: false,
      tier2: true,
      tier3: '15% Off teardowns',
      tier4: 'Priority SLA'
    },
    {
      category: 'Mentorship & Studio',
      name: 'Video Teardowns with Line-by-Line Annotations',
      tier1: false,
      tier2: true,
      tier3: true,
      tier4: true
    },
    {
      category: 'Curriculum & Tooling',
      name: 'Executive Masterclasses & Architecture Blueprints',
      tier1: 'Pay per class',
      tier2: 'Pay per class',
      tier3: 'Included ($500+ value)',
      tier4: 'Company-wide'
    },
    {
      category: 'Curriculum & Tooling',
      name: 'Career Milestone Roadmap & Kanban Tracker',
      tier1: 'Session roadmap',
      tier2: 'Session roadmap',
      tier3: true,
      tier4: 'Manager dashboard'
    },
    {
      category: 'Billing & Enterprise',
      name: 'Itemized Employer L&D Expense Invoices (VAT / Tax ID)',
      tier1: true,
      tier2: true,
      tier3: true,
      tier4: 'Consolidated billing'
    },
    {
      category: 'Billing & Enterprise',
      name: 'Escrow Milestone Protection & Rematch Guarantee',
      tier1: true,
      tier2: true,
      tier3: true,
      tier4: true
    },
    {
      category: 'Billing & Enterprise',
      name: 'SAML / Okta SSO & Dedicated Customer Success Lead',
      tier1: false,
      tier2: false,
      tier3: false,
      tier4: true
    }
  ];

  readonly faqs = signal<FaqItem[]>([
    {
      q: 'Can I expense ProMentor sessions with my company’s L&D stipend?',
      a: 'Yes! Over 82% of our mentees expense their 1:1 sessions, async teardowns, and memberships using their annual employer education or L&D budget ($1,000 to $3,000 typical). After every booking, you receive an itemized PDF invoice detailing the technical competencies covered, complete with company VAT and Tax ID.',
      open: true
    },
    {
      q: 'When am I charged for a 1:1 session?',
      a: 'Your payment card is authorized in escrow when you book, but funds are only released to the mentor after the mentorship session is successfully completed. If your mentor cannot attend or needs to reschedule, you are never charged.',
      open: false
    },
    {
      q: 'What is the 100% Satisfaction Guarantee?',
      a: 'If your session doesn’t deliver high-leverage clarity or actionable progress on your architecture or promotion roadmap, email us within 48 hours and we will rematch you with another vetted mentor or refund 100% of your fee.',
      open: false
    },
    {
      q: 'How does the Async RFC & Code Teardown work?',
      a: 'You submit a link or markdown file of your RFC, system architecture diagram, or pull request alongside your key questions. A vetted Staff Architect or Director records a 10-15 minute screen recording walking through your design line-by-line with actionable architectural annotations within 48 business hours.',
      open: false
    },
    {
      q: 'What is the cancellation and rescheduling policy?',
      a: 'You can reschedule any session for free up to 24 hours prior to the scheduled start time directly from your mentee dashboard. If an unexpected emergency occurs, our support team can reschedule you with zero penalty.',
      open: false
    },
    {
      q: 'Do you offer team packages for engineering departments?',
      a: 'Yes! We partner with VP of Engineering and CTO teams to sponsor Staff+ transitions for their senior ICs. Team accounts include pooled session credits, consolidated quarterly invoicing with purchase orders, and optional manager milestone visibility.',
      open: false
    }
  ]);

  readonly reimburseTemplate = computed(() => {
    return this.cms.parseJson<{
      template_subject?: string;
      template_body?: string;
    }>(this.sections()['reimburse']?.content_json, {
      template_subject: 'L&D Budget Pre-Approval: Technical Architecture Mentorship via ProMentor',
      template_body: `Hi [Manager Name],

I would like to use a portion of my annual professional development / L&D budget ($300–$500) to work with a vetted Staff/Director-level mentor on ProMentor (promentor.com).

My specific goal is to accelerate our team deliverables and develop my Staff-level competencies in:
- System Architecture & distributed RFC reviews (e.g. cache invalidation, latency benchmarks)
- Executive communication and alignment on technical risk
- Preparing high-leverage architectural deliverables for our upcoming quarter

Each session includes a targeted agenda, private recording, and concrete action deliverables. Itemized business receipts with our company name and tax ID are provided for immediate expense submission.

Please let me know if this sounds good to proceed with expensing through our education benefit.

Best regards,
[Your Name]`
    });
  });

  ngOnInit(): void {
    this.loadCms();
    this.paymentRepo.getSubscriptionPlans(true).subscribe({
      next: (plans) => this.livePlans.set(plans || []),
      error: () => {}
    });
  }

  loadCms(): void {
    this.cms.getSections('pricing').subscribe({
      next: (data) => {
        if (data && Object.keys(data).length > 0) {
          this.sections.set(data);
          const parsedFaq = this.cms.parseJson<{ faqs?: FaqItem[] }>(data['faq']?.content_json, null as any);
          if (parsedFaq && parsedFaq.faqs && parsedFaq.faqs.length > 0) {
            this.faqs.set(parsedFaq.faqs.map((f, i) => ({ ...f, open: i === 0 })));
          }
        }
      },
      error: (err) => console.warn('Could not load pricing CMS sections:', err)
    });
  }

  setRole(role: RoleTransition): void {
    this.selectedRole.set(role);
    this.salaryBump.set(this.roleConfigs[role].defaultBump);
  }

  setBillingPeriod(period: 'monthly' | 'annual'): void {
    this.billingPeriod.set(period);
  }

  toggleFaq(index: number): void {
    this.faqs.update(list =>
      list.map((item, i) => (i === index ? { ...item, open: !item.open } : item))
    );
  }

  copyReimbursementText(type: 'preapproval' | 'justification' | 'policy' = 'preapproval'): void {
    if (type === 'policy') return;
    let text = '';
    if (type === 'preapproval') {
      const template = this.reimburseTemplate();
      text = `Subject: ${template.template_subject || 'L&D Budget Pre-Approval: Technical Architecture Mentorship via ProMentor'}\n\n${template.template_body || ''}`;
    } else {
      text = `Expense Justification Note: ProMentor Executive Technical Coaching

Employee: [Your Name]
Department: Engineering / Platform
Expense Amount: $320.00 USD
Category: Professional Development / L&D Benefit

Business Impact & Deliverables Completed:
1. Conducted 1-on-1 technical architectural review on our Q4 platform migration RFC.
2. Verified disaster recovery trade-offs, failover latency bounds, and P99 SLAs with a verified Engineering Director.
3. Prepared and pressure-tested the executive proposal deck for skip-level alignment.

Receipt and VAT invoice attached. Fully compliant with company education reimbursement policy.`;
    }

    navigator.clipboard.writeText(text).then(() => {
      this.copiedTemplate.set(true);
      setTimeout(() => this.copiedTemplate.set(false), 3000);
    });
  }

  downloadPolicyOnePager(): void {
    const text = [
      '========================================================================',
      '        PROMENTOR EMPLOYER L&D REIMBURSEMENT POLICY BRIEF              ',
      '========================================================================',
      'Website: https://promentor.com | Contact: support@promentor.com',
      '',
      'ABOUT PROMENTOR FOR EMPLOYERS:',
      'ProMentor pairs Senior and Staff engineers with verified Engineering Directors',
      'and Staff+ Architects from top-tier tech companies for high-leverage mentorship,',
      'RFC code/architecture teardowns, and leadership development.',
      '',
      'WHY COMPANIES SPONSOR PROMENTOR:',
      '1. Faster Engineering Velocity: Unblocks complex architecture decisions before',
      '   flawed designs reach production code.',
      '2. Staff+ Retention: Senior ICs who receive targeted leadership mentorship are',
      '   3.4x more likely to grow internally rather than seeking external offers.',
      '3. 100% Tax Deductible: Qualifies under standard corporate professional development,',
      '   tuition assistance, and L&D budgets.',
      '',
      'SECURITY & ESCROW PROTECTION:',
      '- All calls are encrypted end-to-end via TLS 256-bit Stripe security.',
      '- Strict NDA and confidentiality terms safeguard proprietary company IP.',
      '- Escrow protection guarantees funds are only released upon verified session completion.',
      '- Itemized PDF receipts provide company legal name, Tax ID, and covered competencies.',
      '',
      'For team packages with pooled credits and central invoicing, contact:',
      'enterprise@promentor.com',
      '========================================================================'
    ].join('\n');

    const blob = new Blob([text], { type: 'text/plain;charset=utf-8' });
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = 'ProMentor-Employer-LD-Policy-Brief.txt';
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    window.URL.revokeObjectURL(url);
  }

  submitTeamInquiry(): void {
    if (!this.teamCompanyName || !this.teamContactEmail) return;
    this.teamModalSubmitted.set(true);
    setTimeout(() => {
      this.teamModalSubmitted.set(false);
      this.showTeamModal.set(false);
      this.teamCompanyName = '';
      this.teamContactEmail = '';
      this.teamNotes = '';
    }, 2500);
  }
}

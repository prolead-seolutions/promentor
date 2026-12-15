import { Injectable, inject } from '@angular/core';
import { Observable, of } from 'rxjs';
import { map, catchError } from 'rxjs/operators';
import { ApiClient } from '../api/api-client.service';
import { PageSection } from '../../domain/models/cms.model';
import { PLATFORM_PRICING_CONFIG } from '../../config/platform-pricing.config';

@Injectable({
  providedIn: 'root'
})
export class CmsService {
  private readonly api = inject(ApiClient);

  getSections(pageKey: 'landing' | 'how-it-works' | 'pricing' | 'site-info' | string): Observable<Record<string, PageSection>> {
    return this.api.get<any>(`/public/pages/${pageKey}/sections`).pipe(
      map((res) => {
        const sections: PageSection[] = Array.isArray(res)
          ? res
          : (Array.isArray(res?.data) ? res.data : []);
        const dict: Record<string, PageSection> = {};
        sections.forEach((s) => {
          if (s && s.section_key) {
            dict[s.section_key] = s;
          }
        });
        return dict;
      }),
      catchError((err) => {
        console.warn(`[CmsService] Failed to load sections for page "${pageKey}", falling back to defaults`, err);
        return of(this.getDefaultSections(pageKey));
      })
    );
  }

  parseJson<T>(contentJson: string | undefined | null, fallback: T): T {
    if (!contentJson) return fallback;
    try {
      const parsed = JSON.parse(contentJson);
      return parsed !== null && parsed !== undefined ? parsed : fallback;
    } catch {
      return fallback;
    }
  }

  getDefaultSections(pageKey: string): Record<string, PageSection> {
    switch (pageKey) {
      case 'landing':
        return {
          hero: {
            page_key: 'landing',
            section_key: 'hero',
            title: "Your next move, mentored by someone who's made it.",
            subtitle: "ProMentor matches you with vetted leaders for focused 1:1 sessions and on-demand masterclasses — so you learn exactly what you need, from people who've actually done it.",
            kicker: 'MENTORSHIP · MASTERCLASSES · REAL MOMENTUM',
            badge: '4.9 Average session rating',
            order_index: 1,
            is_active: true,
            content_json: JSON.stringify({
              highlight: "made it.",
              primary_cta_text: 'Find my mentor',
              primary_cta_link: '/mentee/discovery',
              secondary_cta_text: 'Explore masterclasses',
              secondary_cta_link: '/masterclasses',
              badges: ['4.9/5 Average Rating', '100% Verified Staff+ Mentors', '45-min Structured Sessions']
            })
          },
          marquee: {
            page_key: 'landing',
            section_key: 'marquee',
            title: "Experience built where you're trying to go",
            subtitle: 'Every mentor is a real operator — identity-verified, reference-checked, and accepted at roughly a 1-in-4 rate.',
            kicker: 'AREAS OF EXPERTISE',
            badge: '',
            order_index: 2,
            is_active: true,
            content_json: JSON.stringify({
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
            })
          },
          stats: {
            page_key: 'landing',
            section_key: 'stats',
            title: 'Proven outcomes for engineering leaders',
            subtitle: 'Our mentees grow faster with structured guidance from leaders who have walked the path.',
            kicker: 'MEASURABLE PROOF',
            badge: 'Top Tier',
            order_index: 3,
            is_active: true,
            content_json: JSON.stringify({
              stats: [
                { number: '4.9/5', label: 'Average session rating' },
                { number: '12,000+', label: 'Mentees growing' },
                { number: '846', label: 'Verified mentors' },
                { number: '94%', label: 'Sessions rated worth it' }
              ]
            })
          },
          how: {
            page_key: 'landing',
            section_key: 'how',
            title: 'Matched in minutes. Moving by this week.',
            subtitle: 'Share your goal, meet your mentor, and take actionable next steps.',
            kicker: 'HOW IT WORKS',
            badge: '',
            order_index: 4,
            is_active: true,
            content_json: JSON.stringify({
              steps: [
                { num: '01', title: "Tell us where you're headed", desc: "Share your goal, your role, and the real challenge you're facing right now. Takes two minutes." },
                { num: '02', title: 'Get matched — and see why', desc: 'Our matching shows you best-fit mentors and explains reasoning — goal alignment, relevant experience, availability.' },
                { num: '03', title: 'Meet, and make your move', desc: 'Book a session, meet over video, and leave with a clear next step. No charge until you confirm.' }
              ]
            })
          },
          masterclasses: {
            page_key: 'landing',
            section_key: 'masterclasses',
            title: 'Two ways to grow. One place to do it.',
            subtitle: 'Learn a skill on your own time, or go deep with a mentor one-to-one. Most mentees do both.',
            kicker: 'TWO WAYS TO GROW',
            badge: 'Curated',
            order_index: 5,
            is_active: true,
            content_json: JSON.stringify({
              cta_text: 'Explore masterclasses',
              cta_link: '/masterclasses',
              badge: 'Interactive Live Cohorts'
            })
          },
          mentors: {
            page_key: 'landing',
            section_key: 'mentors',
            title: "Mentors who've done it — and love helping others do it too.",
            subtitle: 'A few of the leaders you could be matched with this week.',
            kicker: 'MEET YOUR MENTORS',
            badge: 'Verified',
            order_index: 6,
            is_active: true,
            content_json: JSON.stringify({
              cta_text: 'See who matches you',
              cta_link: '/mentee/discovery'
            })
          },
          loop: {
            page_key: 'landing',
            section_key: 'loop',
            title: 'One session is good. A system is unstoppable.',
            subtitle: "ProMentor doesn't stop when the call ends. Every insight becomes an action on your roadmap.",
            kicker: 'THE GROWTH LOOP',
            badge: '+31% Clarity',
            order_index: 7,
            is_active: true,
            content_json: JSON.stringify({
              phases: [
                { title: 'Set a goal', desc: 'Name what you want true in 90 days.' },
                { title: 'Get mentor insight', desc: "45 focused minutes with someone who's done it." },
                { title: 'Take action', desc: 'Leave every session with commitments.' },
                { title: 'Hit a milestone', desc: 'Progress lands on your roadmap.' }
              ]
            })
          },
          become: {
            page_key: 'landing',
            section_key: 'become',
            title: 'Turn your experience into impact — and income.',
            subtitle: 'Set your own rate. Own your schedule. We handle matching, scheduling, and payments.',
            kicker: 'BECOME A MENTOR',
            badge: 'Keep 85-90%',
            order_index: 8,
            is_active: true,
            content_json: JSON.stringify({
              cta_text: 'Apply to mentor',
              cta_link: '/mentor/welcome',
              rate_info: 'Set your own hourly consulting rate · Keep 85-90% of earnings'
            })
          },
          testimonials: {
            page_key: 'landing',
            section_key: 'testimonials',
            title: "Real momentum, in mentees' words.",
            subtitle: 'Real feedback from software engineers, tech leads, and engineering directors.',
            kicker: 'MENTEE STORIES',
            badge: 'Verified',
            order_index: 9,
            is_active: true,
            content_json: JSON.stringify({
              items: [
                {
                  quote: 'I booked one session with Maya to prep for a promotion conversation. I walked in with a plan instead of nerves — and was approved for Director within 30 days.',
                  author: 'Jordan M.',
                  role: 'Product Lead, Linear Labs'
                },
                {
                  quote: 'The match explanation sold me. I could see exactly why this mentor fit, so I actually trusted the first session.',
                  author: 'Priya R.',
                  role: 'Engineering Manager, Vercel alumni'
                },
                {
                  quote: 'I took a masterclass on a Tuesday night and used the template in a client pitch on Thursday. Then I booked the instructor for a 1:1.',
                  author: 'Diego L.',
                  role: 'Consultant & Startup Founder'
                }
              ]
            })
          },
          pricing: {
            page_key: 'landing',
            section_key: 'pricing',
            title: 'Simple, honest, and yours to control.',
            subtitle: 'No subscription. No lock-in. Pay for a session when you book one, or buy a masterclass once and keep it for life.',
            kicker: 'TRANSPARENT PRICING',
            badge: 'Zero Risk',
            order_index: 10,
            is_active: true,
            content_json: JSON.stringify({
              cta_text: 'View full pricing',
              cta_link: '/pricing'
            })
          },
          final: {
            page_key: 'landing',
            section_key: 'final',
            title: 'Your next move is one conversation away.',
            subtitle: "Get matched in minutes — free, with no card and no commitment. Meet someone who's been exactly where you're standing.",
            kicker: 'GET STARTED TODAY',
            badge: 'Free to start',
            order_index: 11,
            is_active: true,
            content_json: JSON.stringify({
              primary_cta_text: 'Find my mentor',
              primary_cta_link: '/mentee/discovery',
              secondary_cta_text: 'Explore masterclasses',
              secondary_cta_link: '/masterclasses'
            })
          }
        };

      case 'how-it-works':
        return {
          hero: {
            page_key: 'how-it-works',
            section_key: 'hero',
            title: 'How high-velocity mentorship turns ambitions into career velocity.',
            subtitle: 'No superficial advice or generic coffee chats. ProMentor connects ambitious engineers directly with vetted executives who’ve built hyperscale architectures.',
            kicker: 'THE PROMENTOR METHODOLOGY',
            badge: 'Top 3% Acceptance',
            order_index: 1,
            is_active: true,
            content_json: JSON.stringify({
              primary_cta_text: 'Browse vetted mentors',
              primary_cta_link: '/mentors',
              secondary_cta_text: 'View transparent pricing',
              secondary_cta_link: '/pricing'
            })
          },
          tabs: {
            page_key: 'how-it-works',
            section_key: 'tabs',
            title: 'Mentee & Mentor Paths',
            subtitle: 'Explore how ProMentor works whether you are receiving guidance or sharing expertise.',
            kicker: 'TWO PERSPECTIVES',
            badge: '',
            order_index: 2,
            is_active: true,
            content_json: JSON.stringify({
              mentee_label: 'For Engineers & Mentees',
              mentor_label: 'For Senior Leaders & Mentors'
            })
          },
          steps: {
            page_key: 'how-it-works',
            section_key: 'steps',
            title: 'From vague career goals to undeniable proof-points.',
            subtitle: 'Every milestone in ProMentor builds toward a tangible promotion packet, architectural deliverable, or leadership charter.',
            kicker: 'THE FOUR-STAGE SYSTEM',
            badge: 'Stage by Stage',
            order_index: 3,
            is_active: true,
            content_json: JSON.stringify({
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
            })
          },
          compare: {
            page_key: 'how-it-works',
            section_key: 'compare',
            title: 'Why traditional options fail high-achieving engineers.',
            subtitle: 'Courses teach theory. Mentors debug your exact career and architectural challenges.',
            kicker: 'THE PROMENTOR ADVANTAGE',
            badge: 'Side-by-Side',
            order_index: 4,
            is_active: true,
            content_json: JSON.stringify({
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
            })
          },
          mentor_steps: {
            page_key: 'how-it-works',
            section_key: 'mentor_steps',
            title: 'High-leverage mentorship on your own terms.',
            subtitle: 'You’ve navigated the hardest technical battles and organizational ladders. Now guide the next generation without administrative friction.',
            kicker: 'GIVE BACK & BUILD YOUR LEGACY',
            badge: 'For Leaders',
            order_index: 5,
            is_active: true,
            content_json: JSON.stringify({
              cta_text: 'Apply as a mentor',
              cta_link: '/mentor/apply'
            })
          },
          faq: {
            page_key: 'how-it-works',
            section_key: 'faq',
            title: 'Everything you need to know about how it works.',
            subtitle: 'Answers to common questions about matching, booking, and satisfaction.',
            kicker: 'FREQUENTLY ASKED QUESTIONS',
            badge: 'FAQ',
            order_index: 6,
            is_active: true,
            content_json: JSON.stringify({
              faqs: [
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
                  q: 'How do Async RFC and Architecture Teardowns work?',
                  a: 'Submit a link or PDF of your architecture diagram, RFC doc, or GitHub pull request with up to 3 specific focus questions. Your mentor records a comprehensive 10-15 minute screen teardown with inline feedback within 48 hours.',
                  open: false
                },
                {
                  q: 'Can I expense ProMentor sessions through my company?',
                  a: 'Yes, over 80% of our active mentees expense their sessions under company Learning & Development (L&D) budgets. We provide itemized business invoices with VAT/Tax registration details upon completion.',
                  open: false
                }
              ]
            })
          },
          cta: {
            page_key: 'how-it-works',
            section_key: 'cta',
            title: 'Find the leader who’s already solved your next challenge.',
            subtitle: 'No subscription lock-in. Book a focused session and build undeniable career proof.',
            kicker: 'START TODAY',
            badge: 'Zero Risk',
            order_index: 7,
            is_active: true,
            content_json: JSON.stringify({
              primary_cta_text: 'Browse vetted mentors',
              primary_cta_link: '/mentors',
              secondary_cta_text: 'Explore Masterclasses',
              secondary_cta_link: '/masterclasses'
            })
          }
        };

      case 'pricing':
        return {
          hero: {
            page_key: 'pricing',
            section_key: 'hero',
            title: 'Invest in the promotion that pays for itself.',
            subtitle: 'No hidden fees or compulsory subscriptions. Pay per session with transparent rates set by vetted leaders, or accelerate with our Pro Mentee toolkit.',
            kicker: 'TRANSPARENT, HIGH-ROI PRICING',
            badge: '100% Satisfaction Guarantee',
            order_index: 1,
            is_active: true,
            content_json: JSON.stringify({
              trust_points: [
                '100% Satisfaction Guarantee',
                '82% Expensed via Company L&D',
                'Zero Hidden Platform Fees',
                'Secure Stripe 256-Bit TLS'
              ]
            })
          },
          plans: {
            page_key: 'pricing',
            section_key: 'plans',
            title: 'Choose the format that matches your goals',
            subtitle: 'Flexible options designed for individual contributors, tech leads, and rising engineering leaders.',
            kicker: 'MENTEE PLANS & SESSIONS',
            badge: 'Flexible',
            order_index: 2,
            is_active: true,
            content_json: JSON.stringify({
              plans: [
                {
                  id: 'live',
                  name: '1:1 Live Deep-Dives',
                  price: PLATFORM_PRICING_CONFIG.sessionPriceBand,
                  period: '/ 45-min session',
                  tagline: 'Focused, high-touch video strategy session with a verified Staff+ leader.',
                  features: [
                    'Direct 1:1 live video with session recording',
                    'Interactive RFC & code scratchpad',
                    'Structured executive action commitments',
                    '100% Money-Back Satisfaction Guarantee',
                    'Direct Stripe Escrow protection'
                  ],
                  ctaText: 'Browse Mentors & Rates',
                  ctaLink: '/mentors'
                },
                {
                  id: 'async',
                  name: 'Async Architecture Teardown',
                  price: '$160',
                  period: '/ comprehensive review',
                  tagline: 'Fast turnaround architectural review without coordinating calendar schedules.',
                  features: [
                    'Guaranteed 48-hour business turnaround',
                    '10-15 minute video commentary',
                    'Line-by-line annotations on RFC or PR',
                    'P99 latency & edge-case stress testing',
                    'Downloadable summary for stakeholders'
                  ],
                  ctaText: 'Submit RFC for Review',
                  ctaLink: '/mentee/discovery'
                },
                {
                  id: 'pro',
                  name: 'Pro Accelerator Mentee Plan',
                  badge: 'MOST POPULAR',
                  badgeClass: 'pill-gold',
                  price: '$49',
                  period: '/ month',
                  tagline: 'The unfair advantage for senior engineers actively preparing for Staff & Director promos.',
                  features: [
                    '15% off all 1:1 sessions & async reviews',
                    'Unlimited 24/7 AI Career Coach sessions',
                    'Exclusive Masterclass Library access',
                    'Kanban promotion roadmap & proof tracker',
                    'Priority booking slot reservations'
                  ],
                  ctaText: 'Start 14-Day Free Trial',
                  ctaLink: '/mentee/billing',
                  popular: true
                },
                {
                  id: 'teams',
                  name: 'ProMentor for Teams',
                  badge: 'ENTERPRISE',
                  badgeClass: 'pill-navy',
                  price: 'Custom',
                  period: '/ cohort pricing',
                  tagline: 'Empower your high-performing engineering org with external executive perspective.',
                  features: [
                    'Pooled company session credits',
                    'Consolidated VAT & PO quarterly invoicing',
                    'SAML / Okta SSO integration',
                    'Dedicated Customer Success Partner',
                    'Manager alignment & growth analytics'
                  ],
                  ctaText: 'Contact Enterprise Team',
                  ctaLink: '/contact'
                }
              ]
            })
          },
          teams: {
            page_key: 'pricing',
            section_key: 'teams',
            title: 'Accelerate promotion velocity across your engineering org.',
            subtitle: 'Equip your high-performing Senior and Staff ICs with external executive perspective. Pooled company session credits, centralized quarterly invoicing, and manager alignment.',
            kicker: 'PROMENTOR FOR ENGINEERING TEAMS',
            badge: 'Enterprise Ready',
            order_index: 3,
            is_active: true,
            content_json: JSON.stringify({
              cta_text: 'Request Team Cohort Invoicing',
              cta_link: '/contact',
              features: [
                'Pooled company credits',
                'Consolidated VAT & PO Invoicing',
                'Dedicated Customer Success',
                'SAML / Okta SSO'
              ]
            })
          },
          roi: {
            page_key: 'pricing',
            section_key: 'roi',
            title: 'The Promotion ROI & Payback Calculator',
            subtitle: 'Calculate how rapidly targeted architecture coaching and pushback simulation pay for themselves upon your next promotion cycle.',
            kicker: 'THE NUMBERS SPEAK FOR THEMSELVES',
            badge: 'ROI Calculator',
            order_index: 4,
            is_active: true,
            content_json: JSON.stringify({
              metrics: [
                { title: 'Average Senior TC', value: '$185,000' },
                { title: 'Average Staff+ TC', value: '$295,000' },
                { title: 'Annual Comp Lift', value: '+$110,000' },
                { title: 'Estimated ROI', value: '45x' }
              ]
            })
          },
          matrix: {
            page_key: 'pricing',
            section_key: 'matrix',
            title: 'Compare all capabilities & tiers.',
            subtitle: 'Everything you need to select the right cadence for your career goals.',
            kicker: 'DETAILED BREAKDOWN',
            badge: 'Full Matrix',
            order_index: 5,
            is_active: true,
            content_json: JSON.stringify({
              rows: []
            })
          },
          reimburse: {
            page_key: 'pricing',
            section_key: 'reimburse',
            title: 'Get your company to sponsor your growth.',
            subtitle: 'Over 82% of ProMentor sessions and mentee plans are funded by corporate professional development stipends. Use our verified artifacts to secure approval from your manager.',
            kicker: 'EMPLOYER L&D REIMBURSEMENT',
            badge: 'Expensable',
            order_index: 6,
            is_active: true,
            content_json: JSON.stringify({
              template_subject: 'L&D Budget Pre-Approval: Technical Mentorship via ProMentor',
              template_body: 'Hi [Manager Name],\nI\'d like to use a portion of my annual professional development budget to work with a vetted Staff/Director-level mentor on ProMentor (promentor.com).\n\nMy specific goal is to accelerate our team deliverables in:\n- System Architecture & distributed RFC reviews\n- Executive communication and alignment on technical risk\n- Preparing high-leverage architectural deliverables for Q4\n\nItemized business receipts with our company name and Tax ID are provided.'
            })
          },
          faq: {
            page_key: 'pricing',
            section_key: 'faq',
            title: 'Frequently asked questions about pricing & payment.',
            subtitle: 'Everything you need to know about invoices, corporate expensing, and guarantees.',
            kicker: 'BILLING & GUARANTEES',
            badge: 'FAQ',
            order_index: 7,
            is_active: true,
            content_json: JSON.stringify({
              faqs: [
                {
                  q: 'How does session payment and the Stripe Escrow work?',
                  a: 'When you book a 1:1 session or async teardown, your payment is authorized via Stripe but held safely in Escrow. Your card is only charged once the session is completed and both parties confirm the session objectives were met.',
                  open: true
                },
                {
                  q: 'How does the 100% Satisfaction Guarantee work?',
                  a: 'If your first session does not meet your expectations or fails to deliver actionable clarity, simply click "Request Review" in your session dashboard within 48 hours. Our operations team will issue an immediate 100% refund or rematch you with another Staff+ leader at zero cost.',
                  open: false
                },
                {
                  q: 'Can I get an itemized VAT invoice for my employer?',
                  a: 'Yes. Upon booking or subscription renewal, ProMentor automatically generates an itemized PDF invoice including your organization\'s legal entity name, address, and VAT / Tax ID number suitable for finance expensing.',
                  open: false
                },
                {
                  q: 'Can I cancel or pause my Pro Accelerator Mentee Plan anytime?',
                  a: 'Yes, absolutely. You can cancel or pause your plan with one click in your Account Billing portal at any time. You will retain all Pro privileges until the end of your current billing cycle.',
                  open: false
                },
                {
                  q: 'Do mentor session credits expire?',
                  a: 'No. Any session credits purchased individually or as part of a team bundle remain valid for a full 12 months from the date of purchase.',
                  open: false
                }
              ]
            })
          },
          cta: {
            page_key: 'pricing',
            section_key: 'cta',
            title: 'Ready to level up with someone who’s been there?',
            subtitle: 'No subscription required. Choose a mentor, set your agenda, and accelerate your career trajectory.',
            kicker: 'ZERO RISK GUARANTEE',
            badge: 'Get Started',
            order_index: 8,
            is_active: true,
            content_json: JSON.stringify({
              primary_cta_text: 'Browse vetted mentors',
              primary_cta_link: '/mentors',
              secondary_cta_text: 'Read how it works',
              secondary_cta_link: '/how-it-works'
            })
          }
        };

      default:
        return {};
    }
  }
}

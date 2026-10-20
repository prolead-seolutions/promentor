import { Component, computed, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';

interface ScreenItem {
  id: string; // 'S01'
  title: string;
  domain: 'Public' | 'Member' | 'Mentor' | 'Masterclass' | 'Admin';
  route: string;
  desc: string;
  badge?: string;
}

@Component({
  selector: 'app-hub',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './hub.component.html',
  styleUrl: './hub.component.scss'
})
export class HubComponent {
  readonly searchQuery = signal('');
  readonly selectedDomain = signal<'All' | 'Public' | 'Member' | 'Mentor' | 'Masterclass' | 'Admin'>('All');

  readonly allScreens: ScreenItem[] = [
    // Public & Access
    { id: 'S01', title: 'Marketing Landing Page', domain: 'Public', route: '/', desc: 'Editorial hero, verified leaders, social proof, dynamic matching preview, and CTA.', badge: 'Core' },
    { id: 'S02', title: 'Sign Up', domain: 'Public', route: '/signup', desc: 'Role-based registration (Mentee vs Mentor) with 2-minute onboarding guarantee.' },
    { id: 'S03', title: 'Sign In', domain: 'Public', route: '/login', desc: 'Secure email/password authentication, social login, and instant role switching.' },
    { id: 'S04', title: 'Member Onboarding', domain: 'Public', route: '/onboarding', desc: 'Multi-step goal selector, 90-day trajectory alignment, and skill preference tiles.' },

    // Member Domain
    { id: 'S05', title: 'Member Dashboard', domain: 'Member', route: '/member/dashboard', desc: 'Next session countdown, 90-day goal status, recommended matches, and learning metrics.', badge: 'Home' },
    { id: 'S06', title: 'Member Profile', domain: 'Member', route: '/member/profile', desc: 'Personal bio, career objectives, resume highlights, and linked accounts.' },
    { id: 'S07', title: 'Notifications Center', domain: 'Member', route: '/member/notifications', desc: 'Session reminders, escrow confirmations, and mentor message alerts.' },
    { id: 'S08', title: 'AI Match, Explained', domain: 'Member', route: '/member/ai-match', desc: '98% compatibility breakdown analyzing industry, trajectory, and skill gaps.' },
    { id: 'S09', title: 'Discovery & Marketplace', domain: 'Member', route: '/member/discovery', desc: 'Filter mentors by domain, hourly rate, rating, and verified leadership badges.' },
    { id: 'S10', title: 'Mentor Profile', domain: 'Member', route: '/member/mentor-profile', desc: 'Full mentor dossier: bio, credentials, verified track record, topics, and calendar.' },
    { id: 'S11', title: 'AI Career Coach', domain: 'Member', route: '/member/coach', desc: 'Interactive AI coaching assistant between sessions for memo reviews and prep.' },
    { id: 'S12', title: 'Session Booking Flow', domain: 'Member', route: '/member/booking', desc: 'Select date, time slot, duration, agenda topics, and session focus notes.' },
    { id: 'S13', title: 'Escrow Payment Checkout', domain: 'Member', route: '/member/payment', desc: 'Stripe Payment Element integration, escrow protection, promo codes, and fee breakdown.' },
    { id: 'S14', title: 'Booking Confirmation', domain: 'Member', route: '/member/confirmed', desc: 'Confirmed booking receipt, calendar invite ICS download, and preparation instructions.' },
    { id: 'S15', title: 'My Sessions', domain: 'Member', route: '/member/sessions', desc: 'Upcoming scheduled sessions, past session archive, prep materials, and notes.' },
    { id: 'S16', title: 'Live Session Room', domain: 'Member', route: '/member/session-room', desc: 'Video session room simulator with agenda checklist, live scratchpad, and timer.' },
    { id: 'S17', title: 'Session Review & Rating', domain: 'Member', route: '/member/review', desc: '5-star evaluation, qualitative feedback tags, and mentor testimonial submission.' },
    { id: 'S18', title: 'Progress & Session Thirteen', domain: 'Member', route: '/member/progress', desc: 'Milestone achievement celebration and career velocity trajectory analysis.' },
    { id: 'S19', title: 'Career Roadmap', domain: 'Member', route: '/member/roadmap', desc: 'Step-by-step career milestones to Director/VP tier with actionable checklist.' },
    { id: 'S20', title: 'Learning Hub', domain: 'Member', route: '/member/learning', desc: 'Curated articles, enrolled masterclasses, and executive playbooks.' },
    { id: 'S21', title: 'Messages & Chat', domain: 'Member', route: '/member/messages', desc: 'Direct asynchronous chat between mentee and mentor with file attachments.' },
    { id: 'S22', title: 'Billing & Invoices', domain: 'Member', route: '/member/billing', desc: 'Escrow payment receipts, payment methods management, and download invoices.' },

    // Mentor Domain
    { id: 'S23', title: 'Become a Mentor', domain: 'Mentor', route: '/mentor/welcome', desc: 'Mentor value proposition, earnings calculator, community vetting, and expectations.' },
    { id: 'S24', title: 'Mentor Application', domain: 'Mentor', route: '/mentor/apply', desc: 'Credential verification, LinkedIn sync, domain expertise, and hourly rate selection.' },
    { id: 'S25', title: 'Application Submitted', domain: 'Mentor', route: '/mentor/submitted', desc: 'Under review confirmation screen with 48-hour SLA explanation.' },
    { id: 'S26', title: 'Mentor Activation', domain: 'Mentor', route: '/mentor/activation', desc: 'Welcome onboarding, Stripe Connect payout setup, and calendar sync.' },
    { id: 'S27', title: 'Mentor Dashboard', domain: 'Mentor', route: '/mentor/dashboard', desc: 'Monthly earnings summary, pending session requests, upcoming calendar, and ratings.' },
    { id: 'S28', title: 'Session Requests', domain: 'Mentor', route: '/mentor/requests', desc: 'Review mentee booking requests with Accept, Reschedule, or Decline options.' },
    { id: 'S29', title: 'Request Deep-Dive', domain: 'Mentor', route: '/mentor/requests/sess_101', desc: 'Full mentee request dossier with 90-day objectives and pre-session memo.' },
    { id: 'S30', title: 'Mentor Schedule', domain: 'Mentor', route: '/mentor/sessions', desc: 'Comprehensive schedule of all booked sessions, meeting links, and history.' },
    { id: 'S31', title: 'Session Preparation', domain: 'Mentor', route: '/mentor/prep', desc: 'Mentor prep notes, mentee background notes, and shared agenda planner.' },
    { id: 'S32', title: 'Mentees Directory', domain: 'Mentor', route: '/mentor/mentees', desc: 'Roster of active and alumni mentees with progression metrics.' },
    { id: 'S33', title: 'Availability Scheduler', domain: 'Mentor', route: '/mentor/availability', desc: 'Set weekly recurring time blocks, buffer intervals, and vacation mode.' },
    { id: 'S34', title: 'Earnings & Payouts', domain: 'Mentor', route: '/mentor/earnings', desc: 'Escrow payout ledger, completed sessions revenue, and Stripe Connect status.' },

    // Masterclasses
    { id: 'S35', title: 'Masterclasses Catalog', domain: 'Masterclass', route: '/masterclasses', desc: 'Browse executive-led video masterclasses with ratings and student counts.' },
    { id: 'S36', title: 'Masterclass Detail', domain: 'Masterclass', route: '/masterclasses/mc_01', desc: 'Course syllabus, instructor credentials, sample lesson previews, and enroll CTA.' },
    { id: 'S37', title: 'Masterclass Checkout', domain: 'Masterclass', route: '/masterclasses/checkout/mc_01', desc: 'Instant 1-click checkout with lifetime access and money-back guarantee.' },
    { id: 'S38', title: 'Masterclass Video Player', domain: 'Masterclass', route: '/masterclasses/player/mc_01', desc: 'Curriculum player, lesson completion toggle, downloadable dossier templates.' },
    { id: 'S39', title: 'Mentor Masterclasses Studio', domain: 'Masterclass', route: '/mentor/masterclasses', desc: 'Creator studio overview of published classes, student reviews, and royalties.' },
    { id: 'S40', title: 'Masterclass Editor', domain: 'Masterclass', route: '/mentor/masterclasses/editor', desc: 'Draft curriculum modules, upload lesson materials, and configure pricing.' },

    // Admin & Ops
    { id: 'S41', title: 'Admin Overview Dashboard', domain: 'Admin', route: '/admin/dashboard', desc: 'Platform health KPIs: gross volume, escrow locked, active sessions, dispute alerts.' },
    { id: 'S42', title: 'Admin Data Modules', domain: 'Admin', route: '/admin/module/members', desc: 'Search and inspect all registered Members, Mentors, Sessions, and Transactions.' },
    { id: 'S43', title: 'Mentor Application Review', domain: 'Admin', route: '/admin/review/app_maya', desc: 'Inspect candidate LinkedIn, verify past leadership roles, and issue Verified badges.' }
  ];

  readonly filteredScreens = computed(() => {
    let list = this.allScreens;
    const dom = this.selectedDomain();
    if (dom !== 'All') {
      list = list.filter(s => s.domain === dom);
    }
    const q = this.searchQuery().toLowerCase().trim();
    if (q) {
      list = list.filter(s =>
        s.id.toLowerCase().includes(q) ||
        s.title.toLowerCase().includes(q) ||
        s.desc.toLowerCase().includes(q) ||
        s.route.toLowerCase().includes(q)
      );
    }
    return list;
  });

  readonly groupedScreens = computed(() => {
    const list = this.filteredScreens();
    const domains: Array<'Public' | 'Member' | 'Mentor' | 'Masterclass' | 'Admin'> = [
      'Public', 'Member', 'Mentor', 'Masterclass', 'Admin'
    ];
    return domains
      .map(d => ({
        domain: d,
        screens: list.filter(s => s.domain === d)
      }))
      .filter(g => g.screens.length > 0);
  });

  onSearch(event: Event): void {
    const target = event.target as HTMLInputElement;
    this.searchQuery.set(target.value);
  }
}

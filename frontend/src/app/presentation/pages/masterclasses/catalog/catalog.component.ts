import { Component, inject, OnInit, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, RouterLink, ActivatedRoute } from '@angular/router';
import { ContentRepository } from '@core/domain/repositories/content.repository';

export interface MasterclassItem {
  id: string;
  title: string;
  instructor: string;
  instructorTitle: string;
  instructorAva: string;
  category: string;
  rating: number;
  price: number;
  bgClass: string;
  description: string;
  lessons: { num: number; title: string; subtitle: string; duration: string }[];
}

@Component({
  selector: 'app-masterclass-catalog',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './catalog.component.html',
  styleUrl: './catalog.component.scss'
})
export class MasterclassCatalogComponent implements OnInit {
  private readonly contentRepo = inject(ContentRepository);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);

  activeTab = signal<'browse' | 'library'>('browse');
  selectedCategory = signal<string>('All');
  savedIds = signal<string[]>(['executive-narrative', 'first-100-customers']);
  selectedClassDetail = signal<MasterclassItem | null>(null);

  categories = ['All', 'Leadership', 'Design', 'Growth', 'Founder', 'Strategy', 'Communication'];

  classes = signal<MasterclassItem[]>([
    {
      id: 'the-promotion-case-playbook',
      title: 'The Promotion Case Playbook',
      instructor: 'Maya Chen',
      instructorTitle: 'VP Product, Northstar',
      instructorAva: 'phM',
      category: 'Leadership',
      rating: 4.9,
      price: 129,
      bgClass: 'phM',
      description: 'Stop hoping your work speaks for itself. Build the one-page case that makes your promotion the obvious decision — the exact framework Maya uses with her 1:1 mentees.',
      lessons: [
        { num: 1, title: 'The promotion myth', subtitle: 'Why great work isn’t enough', duration: '14:20' },
        { num: 2, title: 'Find the org gap', subtitle: 'Position yourself as the fix', duration: '22:10' },
        { num: 3, title: 'Build the one-pager', subtitle: 'Section by section, with template', duration: '28:40' },
        { num: 4, title: 'The "why now" answer', subtitle: 'Rehearse the hard question', duration: '19:05' },
        { num: 5, title: 'The manager conversation', subtitle: 'Scripts and role-play', duration: '24:30' },
        { num: 6, title: 'Handling a no', subtitle: 'Turn it into a plan', duration: '21:15' }
      ]
    },
    {
      id: 'executive-presence',
      title: 'Executive Presence in the Room',
      instructor: 'David Okafor',
      instructorTitle: 'Partner, Horizon Capital',
      instructorAva: 'phO',
      category: 'Communication',
      rating: 4.9,
      price: 149,
      bgClass: 'phO',
      description: 'How to communicate with authority, command rooms of senior executives, and get buy-in for strategic initiatives without confrontation.',
      lessons: [
        { num: 1, title: 'Deconstructing Gravitas', subtitle: 'What actually signals seniority', duration: '18:10' },
        { num: 2, title: 'Room Dynamics & Spatial Control', subtitle: 'Where you sit and when you speak', duration: '24:00' },
        { num: 3, title: 'Defending Decisions Under Fire', subtitle: 'Handling aggressive executive challenges', duration: '31:15' }
      ]
    },
    {
      id: 'portfolio-that-gets-the-offer',
      title: 'Portfolio That Gets the Offer',
      instructor: 'Avery Brooks',
      instructorTitle: 'Design Director, Stripe',
      instructorAva: 'ph8',
      category: 'Design',
      rating: 4.8,
      price: 89,
      bgClass: 'ph8',
      description: 'The exact design case study structure that passes hiring manager screens and gets Principal & Staff level design offers.',
      lessons: [
        { num: 1, title: 'Cut the Fluff', subtitle: 'Showing outcome over process diagrams', duration: '16:40' },
        { num: 2, title: 'The 3 Story Arcs', subtitle: 'Frameworks that hiring managers remember', duration: '22:30' }
      ]
    },
    {
      id: 'first-100-customers',
      title: 'Your First 100 Customers',
      instructor: 'Omar Khalil',
      instructorTitle: 'Founder & CEO, Relay',
      instructorAva: 'ph2',
      category: 'Growth',
      rating: 5.0,
      price: 119,
      bgClass: 'ph2',
      description: 'Zero-budget customer acquisition playbooks for early-stage B2B and consumer tech founders.',
      lessons: [
        { num: 1, title: 'Outbound That Doesn’t Look Like Spam', subtitle: 'Direct founder outreach', duration: '19:45' },
        { num: 2, title: 'Turning Beta Testers into Champions', subtitle: 'Onboarding psychology', duration: '25:10' }
      ]
    },
    {
      id: 'influence-without-authority',
      title: 'Influence Without Authority',
      instructor: 'Ingrid Halvorsen',
      instructorTitle: 'VP Engineering, Monzo',
      instructorAva: 'ph4',
      category: 'Strategy',
      rating: 4.8,
      price: 99,
      bgClass: 'ph4',
      description: 'How to drive cross-functional engineering alignment and execute high-stakes architectural changes across multiple stubborn teams.',
      lessons: [
        { num: 1, title: 'Mapping the Political Matrix', subtitle: 'Identifying true blockers', duration: '21:00' },
        { num: 2, title: 'The Pre-Meeting Strategy', subtitle: 'Winning consensus before voting', duration: '27:30' }
      ]
    },
    {
      id: 'fundraising-from-zero',
      title: 'Fundraising From Zero',
      instructor: 'Omar Khalil',
      instructorTitle: 'Seed & Series A Investor',
      instructorAva: 'ph5',
      category: 'Founder',
      rating: 4.9,
      price: 159,
      bgClass: 'ph5',
      description: 'From deck structure to term sheet negotiation. The complete walkthrough for raising institutional venture capital.',
      lessons: [
        { num: 1, title: 'The Pitch Deck Formula', subtitle: '12 slides that trigger FOMO', duration: '28:10' },
        { num: 2, title: 'Partner Meeting Playbook', subtitle: 'Turning warm leads into term sheets', duration: '34:00' }
      ]
    },
    {
      id: 'executive-narrative',
      title: 'Executive Narrative: Make Them Believe',
      instructor: 'Maya Chen',
      instructorTitle: 'VP Product, Northstar',
      instructorAva: 'ph8',
      category: 'Leadership',
      rating: 4.9,
      price: 129,
      bgClass: 'ph8',
      description: 'Craft high-impact company visions, communicate strategic roadmaps, and align board members behind your ambitious bets.',
      lessons: [
        { num: 1, title: 'The Spine of the Narrative', subtitle: 'Storytelling for executives', duration: '20:15' },
        { num: 2, title: 'Visuals That Clarify', subtitle: 'Presenting data cleanly', duration: '26:50' }
      ]
    }
  ]);

  filteredClasses = computed(() => {
    const cat = this.selectedCategory();
    if (cat === 'All') return this.classes();
    return this.classes().filter(c => c.category === cat);
  });

  savedClasses = computed(() => {
    const sIds = this.savedIds();
    return this.classes().filter(c => sIds.includes(c.id));
  });

  ngOnInit(): void {
    // Check if query param or route has a class id
    this.route.paramMap.subscribe(params => {
      const id = params.get('id');
      if (id) {
        this.openDetail(id);
      }
    });

    // Merge live backend content if available
    this.contentRepo.browseContent().subscribe(items => {
      if (items && items.length > 0) {
        const liveItems: MasterclassItem[] = items.map((it, idx) => ({
          id: it.id,
          title: it.title,
          instructor: it.authorName || 'Lead Mentor',
          instructorTitle: 'Staff Specialist',
          instructorAva: 'ph' + (idx % 8 + 1),
          category: it.type || 'Leadership',
          rating: 4.9,
          price: 129,
          bgClass: 'ph' + (idx % 8 + 1),
          description: it.summary || it.body || 'Comprehensive operator playbook with actionable frameworks.',
          lessons: [
            { num: 1, title: 'Foundations & Overview', subtitle: 'Why this matters', duration: '15:00' },
            { num: 2, title: 'Framework Deep Dive', subtitle: 'Applying the principles', duration: '25:00' }
          ]
        }));
        // Prepend any distinct live items
        const current = this.classes();
        const combined = [...liveItems.filter(l => !current.some(c => c.id === l.id)), ...current];
        this.classes.set(combined);
      }
    });
  }

  isSaved(id: string): boolean {
    return this.savedIds().includes(id);
  }

  toggleSave(id: string, event: Event): void {
    event.stopPropagation();
    if (this.isSaved(id)) {
      this.savedIds.update(ids => ids.filter(i => i !== id));
    } else {
      this.savedIds.update(ids => [...ids, id]);
    }
  }

  openDetail(id: string): void {
    const found = this.classes().find(c => c.id === id) || this.classes()[0];
    this.selectedClassDetail.set(found);
    window.scrollTo({ top: 0, behavior: 'smooth' });
  }

  closeDetail(): void {
    this.selectedClassDetail.set(null);
  }

  goToCheckout(id: string): void {
    this.router.navigate(['/masterclasses/checkout', id]);
  }

  goToPlayer(id: string): void {
    this.router.navigate(['/masterclasses/player', id]);
  }
}

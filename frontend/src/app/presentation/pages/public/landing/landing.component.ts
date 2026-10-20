import { Component, OnInit, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';

interface FaqItem {
  question: string;
  answer: string;
  open: boolean;
}

@Component({
  selector: 'app-landing',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './landing.component.html',
  styleUrl: './landing.component.scss'
})
export class LandingComponent implements OnInit {
  revealed = signal<boolean>(false);

  ngOnInit(): void {
    // Entrance choreography
    setTimeout(() => {
      this.revealed.set(true);
      this.staggerTiles();
    }, 50);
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
  faqs: FaqItem[] = [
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
  ];

  toggleFaq(index: number): void {
    this.faqs[index].open = !this.faqs[index].open;
  }
}

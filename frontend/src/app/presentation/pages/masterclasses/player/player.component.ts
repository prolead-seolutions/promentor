import { Component, inject, OnInit, signal, computed, OnDestroy } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink, ActivatedRoute } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { ApiClient } from '@core/infrastructure/api/api-client.service';

interface PlayerLesson {
  num: number;
  title: string;
  duration: string;
  desc: string;
  resources: { name: string; url: string }[];
}

@Component({
  selector: 'app-masterclass-player',
  standalone: true,
  imports: [CommonModule, RouterLink, FormsModule],
  templateUrl: './player.component.html',
  styleUrl: './player.component.scss'
})
export class MasterclassPlayerComponent implements OnInit, OnDestroy {
  private readonly route = inject(ActivatedRoute);

  classTitle = 'The Promotion Case Playbook';
  currentLessonIndex = signal<number>(2); // Default to lesson 3 like prototype
  completedIndices = signal<number[]>([0, 1]);

  isPlaying = signal<boolean>(false);
  progressPct = signal<number>(42);
  currentTimeSec = signal<number>(724); // 12:04
  speed = signal<number>(1);
  captionsOn = signal<boolean>(false);
  lessonNotes = 'Lead section two with the org gap, not my title.';

  private timerInterval: any = null;

  lessons: PlayerLesson[] = [
    {
      num: 1,
      title: 'The promotion myth',
      duration: '14:20',
      desc: 'Why great work isn’t enough. Understanding how calibration committees and leadership evaluate IC performance.',
      resources: [{ name: 'Calibration-Cheat-Sheet.pdf', url: '#' }]
    },
    {
      num: 2,
      title: 'Find the org gap',
      duration: '22:10',
      desc: 'Position yourself as the fix. Map the business risks your management is worried about and align your initiative to resolve them.',
      resources: [{ name: 'Org-Gap-Matrix.xlsx', url: '#' }]
    },
    {
      num: 3,
      title: 'Build the one-pager',
      duration: '28:40',
      desc: 'Section by section, we build the case document — problem, your fit, the ask. Follow along with the template in resources.',
      resources: [
        { name: 'One-Pager-Template.docx', url: '#' },
        { name: 'Scope-Step-Slide.key', url: '#' }
      ]
    },
    {
      num: 4,
      title: 'The "why now" answer',
      duration: '19:05',
      desc: 'Rehearse the hard question: why should the company promote you now rather than next quarter? Craft your urgency narrative.',
      resources: [{ name: 'Urgency-Framework.pdf', url: '#' }]
    },
    {
      num: 5,
      title: 'The manager conversation',
      duration: '24:30',
      desc: 'Scripts and role-play for your 1:1. How to get your manager to co-author and advocate for your promotion packet.',
      resources: [{ name: '1-on-1-Conversation-Script.docx', url: '#' }]
    },
    {
      num: 6,
      title: 'Handling a no',
      duration: '21:15',
      desc: 'Turn a delay or budget rejection into a documented commitment for the next cycle with clear milestones.',
      resources: [{ name: 'Commitment-Agreement-Template.docx', url: '#' }]
    }
  ];

  currentLesson = computed(() => this.lessons[this.currentLessonIndex()]);

  completedLessonCount = computed(() => this.completedIndices().length);

  completedPct = computed(() => {
    return Math.round((this.completedIndices().length / this.lessons.length) * 100);
  });

  currentTimeFormatted = computed(() => {
    const totalSec = this.currentTimeSec();
    const mins = Math.floor(totalSec / 60);
    const secs = totalSec % 60;
    return `${mins}:${secs < 10 ? '0' : ''}${secs}`;
  });

  ngOnInit(): void {
    this.route.paramMap.subscribe(params => {
      const id = params.get('id');
      if (id && id.includes('kafka')) {
        this.classTitle = 'Kafka Streaming Pipelines at 1M+ RPS';
      } else if (id && id.includes('rag')) {
        this.classTitle = 'Production RAG: Multi-Vector Retrieval';
      }
    });
  }

  ngOnDestroy(): void {
    if (this.timerInterval) {
      clearInterval(this.timerInterval);
    }
  }

  togglePlay(): void {
    this.isPlaying.update(v => !v);
    if (this.isPlaying()) {
      this.timerInterval = setInterval(() => {
        this.currentTimeSec.update(s => s + 1);
        this.progressPct.update(p => Math.min(100, p + 0.1));
      }, 1000);
    } else {
      if (this.timerInterval) clearInterval(this.timerInterval);
    }
  }

  toggleCaptions(): void {
    this.captionsOn.update(v => !v);
  }

  cycleSpeed(): void {
    const s = this.speed();
    if (s === 1) this.speed.set(1.25);
    else if (s === 1.25) this.speed.set(1.5);
    else if (s === 1.5) this.speed.set(2);
    else this.speed.set(1);
  }

  toggleFullscreen(): void {
    if (!document.fullscreenElement) {
      document.documentElement.requestFullscreen().catch(() => {});
    } else {
      document.exitFullscreen().catch(() => {});
    }
  }

  selectLesson(idx: number): void {
    this.currentLessonIndex.set(idx);
    this.currentTimeSec.set(0);
    this.progressPct.set(0);
  }

  isLessonDone(idx: number): boolean {
    return this.completedIndices().includes(idx);
  }

  private readonly api = inject(ApiClient);
  currentClassId = 'the-promotion-case-playbook';

  markCompleteAndNext(): void {
    const idx = this.currentLessonIndex();
    if (!this.completedIndices().includes(idx)) {
      this.completedIndices.update(list => [...list, idx]);
    }

    // Persist lesson progress to backend
    this.api.post(`/analytics/content/${this.currentClassId}/view`, {
      lessonIndex: idx,
      completedAt: new Date().toISOString()
    }).subscribe({
      error: () => {}
    });

    if (idx < this.lessons.length - 1) {
      this.currentLessonIndex.set(idx + 1);
      this.currentTimeSec.set(0);
      this.progressPct.set(0);
    }
  }

  downloadResource(name: string): void {
    const content = `PROMENTOR OPERATOR FRAMEWORK RESOURCE\nAsset: ${name}\nMasterclass: ${this.classTitle}\n\nKey Action Items:\n1. Lead with the organization gap before discussing titles.\n2. Quantify 12-month business risk and platform latency metrics.\n3. Co-author the promotion proposal with skip-level stakeholders.`;
    const blob = new Blob([content], { type: 'text/markdown;charset=utf-8' });
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = name.includes('.') ? name : `${name}.md`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    window.URL.revokeObjectURL(url);
  }
}

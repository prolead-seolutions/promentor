import { Component, inject, OnInit, signal, computed, OnDestroy } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink, ActivatedRoute } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { ApiClient } from '@core/infrastructure/api/api-client.service';
import { ContentRepository } from '@core/domain/repositories/content.repository';

export interface PlayerLesson {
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
  private readonly contentRepo = inject(ContentRepository);
  private readonly api = inject(ApiClient);

  classTitle = signal<string>('Masterclass');
  currentClassId = signal<string>('');
  currentLessonIndex = signal<number>(0);
  completedIndices = signal<number[]>([]);

  isPlaying = signal<boolean>(false);
  progressPct = signal<number>(0);
  currentTimeSec = signal<number>(0);
  speed = signal<number>(1);
  captionsOn = signal<boolean>(false);
  lessonNotes = '';

  private timerInterval: any = null;

  lessons = signal<PlayerLesson[]>([]);

  currentLesson = computed(() => this.lessons()[this.currentLessonIndex()] || null);

  completedLessonCount = computed(() => this.completedIndices().length);

  completedPct = computed(() => {
    const total = this.lessons().length;
    if (total === 0) return 0;
    return Math.round((this.completedIndices().length / total) * 100);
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
      if (id) {
        this.currentClassId.set(id);
        try {
          const savedNotes = localStorage.getItem(`pm_notes_${id}`);
          if (savedNotes) this.lessonNotes = savedNotes;

          const savedCompleted = localStorage.getItem(`pm_completed_${id}`);
          if (savedCompleted) this.completedIndices.set(JSON.parse(savedCompleted));
        } catch {}

        this.contentRepo.getSeriesById(id).subscribe({
          next: (series) => {
            if (series) {
              const cleanTitle = series.title.replace(/^\[Draft\]\s*/, '');
              this.classTitle.set(cleanTitle);

              let parsed: any = null;
              try {
                const raw = (series.description || '')
                  .replace(/&#34;/g, '"')
                  .replace(/&quot;/g, '"')
                  .replace(/&#39;/g, "'")
                  .replace(/&amp;/g, '&');
                if (raw.startsWith('{') || raw.includes('"modules"')) {
                  parsed = JSON.parse(raw);
                }
              } catch {}

              const playerLessons: PlayerLesson[] = [];
              const modules = parsed?.modules || [];
              let lessonCounter = 1;

              modules.forEach((m: any) => {
                (m.lessons || []).forEach((l: any) => {
                  playerLessons.push({
                    num: lessonCounter++,
                    title: `${m.title}: ${l.title}`,
                    duration: l.durationMinutes ? `${l.durationMinutes}:00` : '15:00',
                    desc: l.summary || m.description || parsed?.transformation || '',
                    resources: [
                      { name: `${l.title.replace(/[^a-zA-Z0-9]/g, '-')}-Blueprint.md`, url: l.videoUrl || '#' },
                      { name: 'Architecture-Decision-Record.pdf', url: '#' }
                    ]
                  });
                });
              });

              if (playerLessons.length > 0) {
                this.lessons.set(playerLessons);
                return;
              }
            }

            // Fallback to individual content item
            this.contentRepo.getContentById(id).subscribe({
              next: (item) => {
                if (item) {
                  this.classTitle.set(item.title);
                  const dur = item.durationMinutes ? `${item.durationMinutes}:00` : '20:00';
                  const nameClean = item.title.replace(/[^a-zA-Z0-9]/g, '-');
                  this.lessons.set([
                    {
                      num: 1,
                      title: item.title,
                      duration: dur,
                      desc: item.summary || item.body || '',
                      resources: [{ name: `${nameClean}-Blueprint.md`, url: '#' }]
                    }
                  ]);
                }
              },
              error: () => {}
            });
          },
          error: () => {
            this.contentRepo.getContentById(id).subscribe({
              next: (item) => {
                if (item) {
                  this.classTitle.set(item.title);
                  const dur = item.durationMinutes ? `${item.durationMinutes}:00` : '20:00';
                  const nameClean = item.title.replace(/[^a-zA-Z0-9]/g, '-');
                  this.lessons.set([
                    {
                      num: 1,
                      title: item.title,
                      duration: dur,
                      desc: item.summary || item.body || '',
                      resources: [{ name: `${nameClean}-Blueprint.md`, url: '#' }]
                    }
                  ]);
                }
              },
              error: () => {}
            });
          }
        });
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
    if (this.timerInterval) {
      clearInterval(this.timerInterval);
      this.timerInterval = null;
    }
    if (this.isPlaying()) {
      this.timerInterval = setInterval(() => {
        this.currentTimeSec.update(s => s + 1);
        this.progressPct.update(p => Math.min(100, p + 0.2));
      }, 1000);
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

  onNotesChange(): void {
    const id = this.currentClassId();
    if (id) {
      try {
        localStorage.setItem(`pm_notes_${id}`, this.lessonNotes);
      } catch {}
    }
  }

  markCompleteAndNext(): void {
    const idx = this.currentLessonIndex();
    if (!this.completedIndices().includes(idx)) {
      this.completedIndices.update(list => {
        const nextList = [...list, idx];
        const id = this.currentClassId();
        if (id) {
          try {
            localStorage.setItem(`pm_completed_${id}`, JSON.stringify(nextList));
          } catch {}
        }
        return nextList;
      });
    }

    const classId = this.currentClassId();
    if (classId) {
      this.api.post(`/analytics/content/${classId}/view`, {
        lessonIndex: idx,
        completedAt: new Date().toISOString()
      }).subscribe({ error: () => {} });
    }

    if (idx < this.lessons().length - 1) {
      this.currentLessonIndex.set(idx + 1);
      this.currentTimeSec.set(0);
      this.progressPct.set(0);
    }
  }

  downloadResource(name: string): void {
    const cur = this.currentLesson();
    const content = `# PROMENTOR PLAYBOOK RESOURCE\n\nTitle: ${cur?.title || this.classTitle()}\nAsset: ${name}\n\n## Overview\n${cur?.desc || ''}\n`;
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

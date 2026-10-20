import { Component, signal, computed, inject, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ContentRepository } from '@core/domain/repositories/content.repository';

export interface MasterclassLesson {
  id: string;
  title: string;
  durationMinutes: number;
  videoUrl?: string;
  summary?: string;
  resourcesCount: number;
  ready: boolean;
}

export interface MasterclassModule {
  id: string;
  title: string;
  description: string;
  lessons: MasterclassLesson[];
  expanded?: boolean;
}

export interface PublishedClassItem {
  id: string;
  title: string;
  transformation?: string;
  category?: string;
  level?: string;
  lessonsCount: number;
  price: number;
  publishedDate: string;
  enrolled: number;
  completion: number;
  netEarnings: number;
  bgClass: string;
  modules?: MasterclassModule[];
}

export interface DraftClassItem {
  id: string;
  title: string;
  transformation?: string;
  category?: string;
  level?: string;
  price?: number;
  lessonsCount: number;
  modules?: MasterclassModule[];
}

import { EmptyStateComponent } from '@presentation/components/empty-state/empty-state.component';

@Component({
  selector: 'app-mentor-masterclasses',
  standalone: true,
  imports: [CommonModule, FormsModule, EmptyStateComponent],
  templateUrl: './mentor-masterclasses.component.html',
  styleUrl: './mentor-masterclasses.component.scss'
})
export class MentorMasterclassesComponent implements OnInit {
  private readonly contentRepo = inject(ContentRepository);

  isEditing = signal<boolean>(false);
  editorStep = signal<number>(1);
  publishing = signal<boolean>(false);
  savingDraft = signal<boolean>(false);
  loading = signal<boolean>(false);
  statusMessage = signal<string>('');
  errorMessage = signal<string>('');

  publishedClasses = signal<PublishedClassItem[]>([]);
  draftClasses = signal<DraftClassItem[]>([]);

  monthlyRevenue = computed(() =>
    this.publishedClasses().reduce((acc, c) => acc + (c.netEarnings || 0), 0)
  );

  totalEnrollments = computed(() =>
    this.publishedClasses().reduce((acc, c) => acc + (c.enrolled || 0), 0)
  );

  avgCompletion = computed(() => {
    const list = this.publishedClasses();
    if (!list.length) return 0;
    const total = list.reduce((acc, c) => acc + (c.completion || 0), 0);
    return Math.round(total / list.length);
  });

  // Editor form state (all signals for reactive UI updates)
  editingClassId = signal<string>('');
  editingTitle = signal<string>('');
  editingTransformation = signal<string>('');
  editingCategory = signal<string>('');
  editingLevel = signal<string>('Intermediate');
  editingPrice = signal<number>(129);
  sliderLearners = signal<number>(100);
  rightsConfirmed = signal<boolean>(false);

  // Curriculum modules state
  modules = signal<MasterclassModule[]>([]);

  // Modals state
  activeModuleModal = signal<{ isNew: boolean; module: MasterclassModule } | null>(null);
  activeLessonModal = signal<{ moduleId: string; isNew: boolean; lesson: MasterclassLesson } | null>(null);

  totalLessonsCount = computed(() =>
    this.modules().reduce((acc, m) => acc + (m.lessons?.length || 0), 0)
  );

  totalDurationMinutes = computed(() =>
    this.modules().reduce((acc, m) =>
      acc + (m.lessons?.reduce((sum, l) => sum + (l.durationMinutes || 0), 0) || 0), 0)
  );

  readyLessonsCount = computed(() =>
    this.modules().reduce((acc, m) =>
      acc + (m.lessons?.filter(l => l.ready).length || 0), 0)
  );

  estimatedFee = computed(() => {
    const gross = this.editingPrice() * this.sliderLearners();
    return Math.round(gross * 0.3);
  });

  estimatedKeep = computed(() => {
    const gross = this.editingPrice() * this.sliderLearners();
    return Math.round(gross * 0.7);
  });

  ngOnInit(): void {
    this.loadSeriesFromBackend();
  }

  loadSeriesFromBackend(): void {
    this.loading.set(true);
    this.errorMessage.set('');

    this.contentRepo.listSeries().subscribe({
      next: (seriesList) => {
        this.loading.set(false);
        const pubList: PublishedClassItem[] = [];
        const draftList: DraftClassItem[] = [];

        (seriesList || []).forEach((s) => {
          let parsed: any = null;
          try {
            if (s.description && s.description.startsWith('{')) {
              parsed = JSON.parse(s.description);
            }
          } catch {
            parsed = null;
          }

          const isDraft = s.title.startsWith('[Draft]');
          const cleanTitle = s.title.replace(/^\[Draft\]\s*/, '');
          const modules = parsed?.modules || [];
          const lessonsCount = modules.reduce((acc: number, m: any) => acc + (m.lessons?.length || 0), 0) || (s.itemsCount || 0);

          if (isDraft) {
            draftList.push({
              id: s.id,
              title: cleanTitle,
              transformation: parsed?.transformation || '',
              category: parsed?.category || '',
              level: parsed?.level || 'Intermediate',
              price: parsed?.price || 0,
              lessonsCount,
              modules
            });
          } else {
            pubList.push({
              id: s.id,
              title: cleanTitle,
              transformation: parsed?.transformation || s.description || '',
              category: parsed?.category || '',
              level: parsed?.level || 'Intermediate',
              lessonsCount,
              price: parsed?.price || 0,
              publishedDate: s.itemsCount ? 'Active' : 'Recently',
              enrolled: parsed?.enrolled || 0,
              completion: parsed?.completion || 0,
              netEarnings: parsed?.netEarnings || 0,
              bgClass: 'ph8',
              modules
            });
          }
        });

        this.publishedClasses.set(pubList);
        this.draftClasses.set(draftList);
      },
      error: (err) => {
        this.loading.set(false);
        this.errorMessage.set(err?.error?.message || err?.message || 'Failed to load masterclasses from database.');
      }
    });
  }

  updateCalc(): void {
    // triggers computed signals
  }

  openEditor(item?: any): void {
    if (item && item.title) {
      this.editingClassId.set(item.id || '');
      this.editingTitle.set(item.title);
      this.editingTransformation.set(item.transformation || '');
      this.editingCategory.set(item.category || 'Leadership');
      this.editingLevel.set(item.level || 'Intermediate');
      this.editingPrice.set(item.price || 129);
      if (item.modules && item.modules.length > 0) {
        this.modules.set(JSON.parse(JSON.stringify(item.modules)));
      } else {
        this.modules.set([]);
      }
    } else {
      this.editingClassId.set('');
      this.editingTitle.set('');
      this.editingTransformation.set('');
      this.editingCategory.set('');
      this.editingLevel.set('Intermediate');
      this.editingPrice.set(129);
      this.modules.set([]);
    }

    this.editorStep.set(1);
    this.isEditing.set(true);
    window.scrollTo({ top: 0, behavior: 'smooth' });
  }

  closeEditor(): void {
    this.isEditing.set(false);
  }

  // --- MODULE ACTIONS ---
  addModule(): void {
    const nextIdx = this.modules().length + 1;
    const newMod: MasterclassModule = {
      id: 'mod-' + Date.now(),
      title: `Module ${nextIdx}`,
      description: '',
      expanded: true,
      lessons: []
    };
    this.modules.update(list => [...list, newMod]);
    this.openEditModuleModal(newMod);
  }

  openEditModuleModal(mod: MasterclassModule): void {
    this.activeModuleModal.set({
      isNew: false,
      module: { ...mod }
    });
  }

  saveModuleModal(): void {
    const data = this.activeModuleModal();
    if (!data) return;
    this.modules.update(mods =>
      mods.map(m => m.id === data.module.id ? { ...m, title: data.module.title, description: data.module.description } : m)
    );
    this.activeModuleModal.set(null);
  }

  closeModuleModal(): void {
    this.activeModuleModal.set(null);
  }

  deleteModule(moduleId: string): void {
    if (confirm('Are you sure you want to delete this module and its lessons?')) {
      this.modules.update(mods => mods.filter(m => m.id !== moduleId));
    }
  }

  toggleModuleExpand(moduleId: string): void {
    this.modules.update(mods =>
      mods.map(m => m.id === moduleId ? { ...m, expanded: !m.expanded } : m)
    );
  }

  // --- LESSON ACTIONS ---
  openAddLessonModal(moduleId: string): void {
    const mod = this.modules().find(m => m.id === moduleId);
    const nextNum = (mod?.lessons?.length || 0) + 1;
    this.activeLessonModal.set({
      moduleId,
      isNew: true,
      lesson: {
        id: 'les-' + Date.now(),
        title: `Lesson ${nextNum}`,
        durationMinutes: 15,
        videoUrl: '',
        summary: '',
        resourcesCount: 0,
        ready: false
      }
    });
  }

  openEditLessonModal(moduleId: string, lesson: MasterclassLesson): void {
    this.activeLessonModal.set({
      moduleId,
      isNew: false,
      lesson: { ...lesson }
    });
  }

  saveLessonModal(): void {
    const data = this.activeLessonModal();
    if (!data || !data.lesson.title.trim()) return;

    this.modules.update(mods =>
      mods.map(m => {
        if (m.id !== data.moduleId) return m;

        if (data.isNew) {
          return {
            ...m,
            lessons: [...(m.lessons || []), data.lesson]
          };
        } else {
          return {
            ...m,
            lessons: m.lessons.map(l => l.id === data.lesson.id ? data.lesson : l)
          };
        }
      })
    );
    this.activeLessonModal.set(null);
  }

  closeLessonModal(): void {
    this.activeLessonModal.set(null);
  }

  deleteLesson(moduleId: string, lessonId: string): void {
    this.modules.update(mods =>
      mods.map(m => {
        if (m.id !== moduleId) return m;
        return {
          ...m,
          lessons: m.lessons.filter(l => l.id !== lessonId)
        };
      })
    );
  }

  toggleLessonReady(moduleId: string, lessonId: string): void {
    this.modules.update(mods =>
      mods.map(m => {
        if (m.id !== moduleId) return m;
        return {
          ...m,
          lessons: m.lessons.map(l => l.id === lessonId ? { ...l, ready: !l.ready } : l)
        };
      })
    );
  }

  // --- SAVE DRAFT & PUBLISH ---
  saveDraft(): void {
    this.savingDraft.set(true);
    this.errorMessage.set('');

    const payloadDescription = JSON.stringify({
      transformation: this.editingTransformation(),
      category: this.editingCategory(),
      level: this.editingLevel(),
      price: this.editingPrice(),
      modules: this.modules()
    });

    const draftItem: DraftClassItem = {
      id: this.editingClassId() || '',
      title: this.editingTitle(),
      transformation: this.editingTransformation(),
      category: this.editingCategory(),
      level: this.editingLevel(),
      price: this.editingPrice(),
      lessonsCount: this.totalLessonsCount(),
      modules: this.modules()
    };

    this.contentRepo.createSeries({
      title: `[Draft] ${this.editingTitle()}`,
      description: payloadDescription
    }).subscribe({
      next: (res) => {
        this.savingDraft.set(false);
        draftItem.id = res.id;
        this.draftClasses.update(list => {
          const filtered = list.filter(d => d.title !== this.editingTitle() && d.id !== draftItem.id);
          return [draftItem, ...filtered];
        });
        this.statusMessage.set('Draft saved to database.');
        setTimeout(() => this.statusMessage.set(''), 4000);
      },
      error: (err) => {
        this.savingDraft.set(false);
        const msg = err?.error?.message || err?.message || 'Failed to save draft to the database. Please try again.';
        this.errorMessage.set(msg);
      }
    });
  }

  publishClass(): void {
    if (!this.rightsConfirmed()) {
      this.errorMessage.set('Please verify and confirm content rights before publishing.');
      return;
    }

    if (this.totalLessonsCount() === 0) {
      this.errorMessage.set('Please add at least one lesson before publishing.');
      return;
    }

    this.publishing.set(true);
    this.errorMessage.set('');

    const payloadDescription = JSON.stringify({
      transformation: this.editingTransformation(),
      category: this.editingCategory(),
      level: this.editingLevel(),
      price: this.editingPrice(),
      modules: this.modules()
    });

    this.contentRepo.createSeries({
      title: this.editingTitle(),
      description: payloadDescription
    }).subscribe({
      next: (res) => {
        this.publishing.set(false);
        const newClass: PublishedClassItem = {
          id: res.id,
          title: this.editingTitle(),
          transformation: this.editingTransformation(),
          category: this.editingCategory(),
          level: this.editingLevel(),
          lessonsCount: this.totalLessonsCount(),
          price: this.editingPrice(),
          publishedDate: 'Just now',
          enrolled: 0,
          completion: 0,
          netEarnings: 0,
          bgClass: 'ph8',
          modules: this.modules()
        };
        this.publishedClasses.update(list => [newClass, ...list]);
        this.draftClasses.update(list => list.filter(d => d.title !== this.editingTitle()));
        this.statusMessage.set('Masterclass published successfully!');
        this.closeEditor();
        setTimeout(() => this.statusMessage.set(''), 4000);
      },
      error: (err) => {
        this.publishing.set(false);
        const msg = err?.error?.message || err?.message || 'Failed to publish masterclass to the database. Please check your connection and try again.';
        this.errorMessage.set(msg);
      }
    });
  }
}

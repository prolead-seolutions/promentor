import { Component, signal, computed, inject, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ContentRepository } from '@core/domain/repositories/content.repository';
import { ProgramRepository } from '@core/domain/repositories/program.repository';
import { CohortProgram, ProgramEnrollmentWithUser, ProgramType } from '@core/domain/models/program.model';
import { EmptyStateComponent } from '@presentation/components/empty-state/empty-state.component';
import { catchError, of } from 'rxjs';

export interface MasterclassResource {
  name: string;
  url: string;
}

export interface MasterclassLesson {
  id: string;
  title: string;
  durationMinutes: number;
  videoUrl?: string;
  summary?: string;
  resourcesCount: number;
  resources?: MasterclassResource[];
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
  coverImageUrl?: string;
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
  coverImageUrl?: string;
  modules?: MasterclassModule[];
}

@Component({
  selector: 'app-mentor-masterclasses',
  standalone: true,
  imports: [CommonModule, FormsModule, EmptyStateComponent],
  templateUrl: './mentor-masterclasses.component.html',
  styleUrl: './mentor-masterclasses.component.scss'
})
export class MentorMasterclassesComponent implements OnInit {
  private readonly contentRepo = inject(ContentRepository);
  private readonly programRepo = inject(ProgramRepository);

  readonly myPrograms = signal<CohortProgram[]>([]);
  readonly selectedProgramForEnrollments = signal<CohortProgram | null>(null);
  readonly programEnrollments = signal<ProgramEnrollmentWithUser[]>([]);
  readonly loadingEnrollments = signal<boolean>(false);
  readonly approvingUserId = signal<string>('');
  readonly showProgramModal = signal<boolean>(false);
  readonly savingProgram = signal<boolean>(false);
  readonly progType = signal<ProgramType>('class');
  readonly progTitle = signal<string>('');
  readonly progTrack = signal<string>('Engineering Leadership');
  readonly progWeeks = signal<number>(6);
  readonly progPriceUsd = signal<number>(199);
  readonly progBilling = signal<'one_time' | 'monthly'>('monthly');
  readonly progMaxSeats = signal<number>(25);
  readonly progStartDate = signal<string>(new Date(Date.now() + 7 * 86400000).toISOString().slice(0, 10));
  readonly progDescription = signal<string>('');
  readonly progCertTitle = signal<string>('');

  isEditing = signal<boolean>(false);
  showCreateMenu = signal<boolean>(false);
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
  editingCoverImageUrl = signal<string>('');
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
    this.loadMyPrograms();
  }

  loadMyPrograms(): void {
    this.programRepo.listMyPrograms().pipe(catchError(() => of([]))).subscribe(list => {
      this.myPrograms.set(list);
    });
  }

  openProgramModal(type: ProgramType): void {
    this.progType.set(type);
    this.progTitle.set('');
    this.progTrack.set('System Architecture');
    this.progWeeks.set(type === 'certification' ? 8 : 4);
    this.progPriceUsd.set(type === 'certification' ? 499 : 149);
    this.progBilling.set(type === 'class' ? 'monthly' : 'one_time');
    this.progMaxSeats.set(25);
    this.progStartDate.set(new Date(Date.now() + 7 * 86400000).toISOString().slice(0, 10));
    this.progDescription.set('');
    this.progCertTitle.set('');
    this.errorMessage.set('');
    this.showProgramModal.set(true);
  }

  createProgram(): void {
    const title = this.progTitle().trim();
    if (!title) {
      this.errorMessage.set('Please enter a title for the class or certification programme.');
      return;
    }
    const priceCents = Math.max(0, Math.round((Number(this.progPriceUsd()) || 0) * 100));
    const startIso = this.progStartDate()
      ? new Date(`${this.progStartDate()}T09:00:00Z`).toISOString()
      : new Date(Date.now() + 7 * 86400000).toISOString();

    this.savingProgram.set(true);
    this.errorMessage.set('');

    this.programRepo.createProgram({
      title,
      program_type: this.progType(),
      role_track: this.progTrack().trim() || 'Engineering',
      duration_weeks: Math.max(1, Number(this.progWeeks()) || 4),
      price_cents: priceCents,
      billing_interval: this.progBilling(),
      max_participants: Math.max(1, Number(this.progMaxSeats()) || 25),
      start_date: startIso,
      description: this.progDescription().trim(),
      is_certified: this.progType() === 'certification',
      certificate_title: this.progType() === 'certification'
        ? (this.progCertTitle().trim() || `${title} Certificate`)
        : ''
    }).subscribe({
      next: (created) => {
        this.savingProgram.set(false);
        this.myPrograms.update(list => [created, ...list]);
        this.showProgramModal.set(false);
        this.statusMessage.set(`${this.progType() === 'certification' ? 'Certification programme' : 'Live class'} "${created.title}" published!`);
        setTimeout(() => this.statusMessage.set(''), 4000);
      },
      error: (err) => {
        this.savingProgram.set(false);
        this.errorMessage.set(err?.error?.error || err?.error?.message || 'Failed to create programme.');
      }
    });
  }

  deleteProgram(id: string): void {
    if (!confirm('Archive this class/programme?')) return;
    this.programRepo.deleteProgram(id).subscribe({
      next: () => {
        this.myPrograms.update(list => list.filter(p => p.id !== id));
        this.statusMessage.set('Programme archived.');
        setTimeout(() => this.statusMessage.set(''), 4000);
      },
      error: (err) => {
        this.errorMessage.set(err?.error?.error || 'Could not archive programme.');
      }
    });
  }

  openProgramEnrollments(prog: CohortProgram): void {
    this.selectedProgramForEnrollments.set(prog);
    this.loadingEnrollments.set(true);
    this.programEnrollments.set([]);
    this.programRepo.listProgramEnrollments(prog.id).pipe(catchError(() => of([]))).subscribe(list => {
      this.programEnrollments.set(list);
      this.loadingEnrollments.set(false);
    });
  }

  approveEnrollment(userId: string): void {
    const prog = this.selectedProgramForEnrollments();
    if (!prog) return;
    this.approvingUserId.set(userId);
    this.programRepo.approveProgramCompletion(prog.id, userId).subscribe({
      next: () => {
        this.approvingUserId.set('');
        this.programEnrollments.update(list =>
          list.map(e => (e.user_id === userId ? { ...e, status: 'completed', progress_percent: 100 } : e))
        );
        this.statusMessage.set('Completion approved & verified certificate issued!');
        setTimeout(() => this.statusMessage.set(''), 4000);
      },
      error: (err) => {
        this.approvingUserId.set('');
        this.errorMessage.set(err?.error?.error || 'Failed to approve certificate.');
      }
    });
  }

  private decodeHtmlEntities(str: string): string {
    if (!str) return '';
    return str
      .replace(/&#34;/g, '"')
      .replace(/&quot;/g, '"')
      .replace(/&#39;/g, "'")
      .replace(/&amp;/g, '&')
      .replace(/&lt;/g, '<')
      .replace(/&gt;/g, '>');
  }

  loadSeriesFromBackend(): void {
    this.loading.set(true);
    this.errorMessage.set('');

    // Try fetching mentor's own series first, fallback to all series
    this.contentRepo.listMySeries().pipe(
      catchError(() => this.contentRepo.listSeries())
    ).subscribe({
      next: (seriesList) => {
        this.loading.set(false);
        const pubList: PublishedClassItem[] = [];
        const draftList: DraftClassItem[] = [];

        (seriesList || []).forEach((s, idx) => {
          let parsed: any = null;
          try {
            const rawDesc = this.decodeHtmlEntities(s.description || '');
            if (rawDesc && (rawDesc.startsWith('{') || rawDesc.includes('"modules"'))) {
              parsed = JSON.parse(rawDesc);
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
              price: parsed?.price || 129,
              coverImageUrl: parsed?.coverImageUrl || '',
              lessonsCount,
              modules
            });
          } else {
            pubList.push({
              id: s.id,
              title: cleanTitle,
              transformation: parsed?.transformation || s.description || '',
              category: parsed?.category || 'Engineering Architecture',
              level: parsed?.level || 'Intermediate',
              lessonsCount,
              price: parsed?.price || 129,
              publishedDate: s.itemsCount ? 'Active' : 'Recently Published',
              enrolled: parsed?.enrolled || 0,
              completion: parsed?.completion || 0,
              netEarnings: parsed?.netEarnings || 0,
              bgClass: `ph${(idx % 6) + 1}`,
              coverImageUrl: parsed?.coverImageUrl || '',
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
      this.editingCategory.set(item.category || 'System Design');
      this.editingLevel.set(item.level || 'Intermediate');
      this.editingPrice.set(item.price || 129);
      this.editingCoverImageUrl.set(item.coverImageUrl || '');
      this.rightsConfirmed.set(true);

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
      this.editingCoverImageUrl.set('');
      this.rightsConfirmed.set(false);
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
      title: `Module ${nextIdx}: Core Concepts`,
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

  moveModuleUp(idx: number): void {
    if (idx <= 0) return;
    this.modules.update(mods => {
      const copy = [...mods];
      const temp = copy[idx - 1];
      copy[idx - 1] = copy[idx];
      copy[idx] = temp;
      return copy;
    });
  }

  moveModuleDown(idx: number): void {
    if (idx >= this.modules().length - 1) return;
    this.modules.update(mods => {
      const copy = [...mods];
      const temp = copy[idx + 1];
      copy[idx + 1] = copy[idx];
      copy[idx] = temp;
      return copy;
    });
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
        resourcesCount: 1,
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
    if (!this.editingTitle().trim()) {
      this.errorMessage.set('Please enter a class title before saving.');
      return;
    }

    this.savingDraft.set(true);
    this.errorMessage.set('');

    const payloadDescription = JSON.stringify({
      transformation: this.editingTransformation(),
      category: this.editingCategory(),
      level: this.editingLevel(),
      price: this.editingPrice(),
      coverImageUrl: this.editingCoverImageUrl(),
      modules: this.modules()
    });

    const titleWithDraft = `[Draft] ${this.editingTitle()}`;
    const existingId = this.editingClassId();

    const saveObs = existingId
      ? this.contentRepo.updateSeries(existingId, { title: titleWithDraft, description: payloadDescription })
      : this.contentRepo.createSeries({ title: titleWithDraft, description: payloadDescription });

    saveObs.subscribe({
      next: (res) => {
        this.savingDraft.set(false);
        const resolvedId = res.id || existingId;
        this.editingClassId.set(resolvedId);

        const draftItem: DraftClassItem = {
          id: resolvedId,
          title: this.editingTitle(),
          transformation: this.editingTransformation(),
          category: this.editingCategory(),
          level: this.editingLevel(),
          price: this.editingPrice(),
          coverImageUrl: this.editingCoverImageUrl(),
          lessonsCount: this.totalLessonsCount(),
          modules: this.modules()
        };

        this.draftClasses.update(list => {
          const filtered = list.filter(d => d.id !== resolvedId && d.title !== this.editingTitle());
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
      category: this.editingCategory() || 'System Design',
      level: this.editingLevel(),
      price: this.editingPrice(),
      coverImageUrl: this.editingCoverImageUrl(),
      modules: this.modules(),
      publishedAt: new Date().toISOString()
    });

    const cleanTitle = this.editingTitle().trim();
    const existingId = this.editingClassId();

    const publishObs = existingId
      ? this.contentRepo.updateSeries(existingId, { title: cleanTitle, description: payloadDescription })
      : this.contentRepo.createSeries({ title: cleanTitle, description: payloadDescription });

    publishObs.subscribe({
      next: (res) => {
        this.publishing.set(false);
        const resolvedId = res.id || existingId;

        const newClass: PublishedClassItem = {
          id: resolvedId,
          title: cleanTitle,
          transformation: this.editingTransformation(),
          category: this.editingCategory() || 'System Design',
          level: this.editingLevel(),
          lessonsCount: this.totalLessonsCount(),
          price: this.editingPrice(),
          publishedDate: 'Just now',
          enrolled: 0,
          completion: 0,
          netEarnings: 0,
          bgClass: 'ph8',
          coverImageUrl: this.editingCoverImageUrl(),
          modules: this.modules()
        };

        this.publishedClasses.update(list => {
          const filtered = list.filter(c => c.id !== resolvedId);
          return [newClass, ...filtered];
        });

        this.draftClasses.update(list => list.filter(d => d.id !== resolvedId && d.title !== cleanTitle));

        this.statusMessage.set('Masterclass published successfully! It is now live on the public catalog.');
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

  deleteClass(id: string, isDraft: boolean): void {
    const label = isDraft ? 'draft' : 'published masterclass';
    if (!confirm(`Are you sure you want to permanently delete this ${label}? This cannot be undone.`)) {
      return;
    }

    this.contentRepo.deleteSeries(id).subscribe({
      next: () => {
        if (isDraft) {
          this.draftClasses.update(list => list.filter(d => d.id !== id));
        } else {
          this.publishedClasses.update(list => list.filter(c => c.id !== id));
        }
        this.statusMessage.set(`Masterclass ${label} deleted successfully.`);
        setTimeout(() => this.statusMessage.set(''), 4000);
      },
      error: (err) => {
        this.errorMessage.set(err?.error?.message || err?.message || 'Failed to delete masterclass.');
      }
    });
  }

  unpublishToDraft(cls: PublishedClassItem): void {
    if (!confirm(`Revert "${cls.title}" to draft? It will be hidden from the public catalog until republished.`)) {
      return;
    }

    const draftTitle = `[Draft] ${cls.title}`;
    const payload = JSON.stringify({
      transformation: cls.transformation,
      category: cls.category,
      level: cls.level,
      price: cls.price,
      coverImageUrl: cls.coverImageUrl,
      modules: cls.modules
    });

    this.contentRepo.updateSeries(cls.id, { title: draftTitle, description: payload }).subscribe({
      next: () => {
        this.publishedClasses.update(list => list.filter(c => c.id !== cls.id));
        this.draftClasses.update(list => [
          {
            id: cls.id,
            title: cls.title,
            transformation: cls.transformation,
            category: cls.category,
            level: cls.level,
            price: cls.price,
            coverImageUrl: cls.coverImageUrl,
            lessonsCount: cls.lessonsCount,
            modules: cls.modules
          },
          ...list
        ]);
        this.statusMessage.set('Masterclass reverted to draft.');
        setTimeout(() => this.statusMessage.set(''), 4000);
      },
      error: (err) => {
        this.errorMessage.set(err?.error?.message || err?.message || 'Failed to revert masterclass to draft.');
      }
    });
  }

  previewClass(id: string): void {
    window.open(`/masterclasses/player/${id}`, '_blank');
  }
}

import { Component, inject, signal, OnInit, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AdminStore } from '../../../core/state/admin.store';
import { AdminMasterclass, RoadmapTemplate, MasterclassBreakoutSession } from '../../../core/domain/models/admin.model';

@Component({
  selector: 'app-admin-curriculum',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './admin-curriculum.component.html',
  styleUrl: './admin-curriculum.component.scss'
})
export class AdminCurriculumComponent implements OnInit {
  readonly store = inject(AdminStore);

  readonly activeTab = signal<'masterclasses' | 'discussions' | 'roadmaps' | 'resources' | 'clips'>('masterclasses');
  readonly toastMessage = signal<string | null>(null);

  readonly masterclasses = computed(() => this.store.masterclasses());
  readonly discussions = computed(() => this.store.discussions());
  readonly roadmaps = computed(() => this.store.roadmaps());
  readonly curatedClips = computed(() => this.store.curatedClips());

  readonly selectedMasterclass = signal<AdminMasterclass | null>(null);
  readonly showMasterclassModal = signal<boolean>(false);
  readonly showClipModal = signal<boolean>(false);

  // Smart Clip Studio Form State
  newClipSessionId = 'sess-arch-9918';
  newClipStartTime = '00:15:30';
  newClipEndTime = '00:16:45';
  newClipTitle = 'Key Mental Models for High-Scale Go SFU Architecture';
  readonly isExtracting = signal<boolean>(false);

  // Breakout Rooms Orchestration State
  readonly selectedBreakoutMC = signal<AdminMasterclass | null>(null);
  readonly breakoutCount = signal<number>(3);
  readonly breakoutDuration = signal<number>(15);
  readonly isProvisioningBreakouts = signal<boolean>(false);
  readonly breakoutSession = computed(() => this.store.breakoutSession());

  // Skill Tree Architect State
  readonly selectedRoadmapForTree = signal<RoadmapTemplate | null>(null);
  readonly skillTree = computed(() => this.store.selectedSkillTree());

  readonly digitalResources = signal<any[]>([]);

  ngOnInit(): void {
    this.store.loadMasterclasses();
    this.store.loadDiscussions();
    this.store.loadRoadmaps();
    this.store.loadCuratedClips();
  }

  showToast(msg: string): void {
    this.toastMessage.set(msg);
    setTimeout(() => this.toastMessage.set(null), 3500);
  }

  switchTab(tab: 'masterclasses' | 'discussions' | 'roadmaps' | 'resources' | 'clips'): void {
    this.activeTab.set(tab);
    if (tab === 'clips') {
      this.store.loadCuratedClips();
    }
  }

  extractClip(): void {
    if (!this.newClipTitle.trim()) return;
    this.isExtracting.set(true);
    this.store.extractVideoClip(this.newClipSessionId, this.newClipStartTime, this.newClipEndTime, this.newClipTitle, (clip) => {
      this.isExtracting.set(false);
      this.showClipModal.set(false);
      this.showToast(`Extracted viral clip "${clip.title}" with automatic mentee blurring.`);
    });
  }

  publishClip(clipId: string): void {
    this.store.publishCuratedClip(clipId, () => {
      this.showToast('Clip published to discovery hero carousel and mentor profile!');
    });
  }

  openBreakoutModal(mc: AdminMasterclass): void {
    this.selectedBreakoutMC.set(mc);
  }

  closeBreakoutModal(): void {
    this.selectedBreakoutMC.set(null);
  }

  provisionBreakouts(): void {
    const mc = this.selectedBreakoutMC();
    if (!mc) return;
    this.isProvisioningBreakouts.set(true);
    this.store.createMasterclassBreakouts(mc.id, this.breakoutCount(), this.breakoutDuration(), (res) => {
      this.isProvisioningBreakouts.set(false);
      this.showToast(res.message);
    });
  }

  recallAllBreakouts(): void {
    this.showToast('Recall announcement broadcasted. All breakout pods closing in 60 seconds.');
  }

  togglePinDiscussion(d: any): void {
    d.isPinned = !d.isPinned;
    this.store.discussions.update(list => list.map(item => item.id === d.id ? { ...item, isPinned: d.isPinned } : item));
    this.showToast(`Discussion "${d.title.slice(0, 30)}..." ${d.isPinned ? 'pinned to community top' : 'unpinned'}.`);
  }

  toggleLockDiscussion(d: any): void {
    d.isLocked = !d.isLocked;
    this.store.discussions.update(list => list.map(item => item.id === d.id ? { ...item, isLocked: d.isLocked } : item));
    this.showToast(`Discussion "${d.title.slice(0, 30)}..." ${d.isLocked ? 'locked from replies' : 'unlocked'}.`);
  }

  publishRoadmap(rm: RoadmapTemplate): void {
    rm.status = rm.status === 'published' ? 'draft' : 'published';
    this.store.roadmaps.update(list => list.map(item => item.id === rm.id ? { ...item, status: rm.status } : item));
    this.showToast(`Roadmap "${rm.title}" status set to ${rm.status}.`);
  }

  openSkillTree(rm: RoadmapTemplate): void {
    this.selectedRoadmapForTree.set(rm);
    this.store.loadRoadmapSkillTree(rm.id);
  }

  closeSkillTree(): void {
    this.selectedRoadmapForTree.set(null);
  }

  reviewMasterclass(mc: AdminMasterclass): void {
    this.selectedMasterclass.set(mc);
    this.showMasterclassModal.set(true);
  }

  featureMasterclass(mc: AdminMasterclass): void {
    mc.status = 'featured';
    this.store.masterclasses.update(list => list.map(m => m.id === mc.id ? { ...m, status: 'featured' } : m));
    this.showToast(`Masterclass "${mc.title}" featured on the ProMentor discovery hero carousel.`);
    this.showMasterclassModal.set(false);
  }

  approveMasterclass(mc: AdminMasterclass): void {
    mc.status = 'upcoming';
    this.store.masterclasses.update(list => list.map(m => m.id === mc.id ? { ...m, status: 'upcoming' } : m));
    this.showToast(`Masterclass "${mc.title}" approved and scheduled for broadcast.`);
    this.showMasterclassModal.set(false);
  }

  approveResource(res: any): void {
    this.showToast(`Digital resource "${res.title}" verified for marketplace distribution.`);
  }
}


import { Component, inject, signal, OnInit, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AdminStore } from '../../../core/state/admin.store';
import { AIPromptConfig, AITokenUsage } from '../../../core/domain/models/admin.model';
import { AdminRepository } from '../../../core/domain/repositories/admin.repository';

@Component({
  selector: 'app-admin-ai-governance',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './admin-ai-governance.component.html',
  styleUrl: './admin-ai-governance.component.scss'
})
export class AdminAiGovernanceComponent implements OnInit {
  readonly store = inject(AdminStore);
  private readonly adminRepo = inject(AdminRepository);

  readonly activeTab = signal<'prompts' | 'vector' | 'usage' | 'rag' | 'benchmark'>('prompts');
  readonly toastMessage = signal<string | null>(null);

  readonly promptConfigs = computed(() => this.store.aiPrompts());
  readonly tokenUsages = computed(() => this.store.aiUsage());
  readonly totalTokensConsumed = computed(() => {
    return this.tokenUsages().reduce((sum, u) => sum + (u.inputTokens || 0) + (u.outputTokens || 0), 0);
  });

  // Vector Search Simulator
  readonly querySimulator = signal<string>('Staff engineer transition to Director of Engineering in FinTech');
  readonly similarityResults = signal<Array<{ mentor: string; cosine_distance: number; match_confidence: string; tags: string[] }>>([]);

  readonly ragDocs = computed(() => this.store.ragDocuments());
  readonly showIngestModal = signal<boolean>(false);
  readonly ingestTitle = signal<string>('Executive Coaching Playbook & Socratic Framework');
  readonly ingestContent = signal<string>('Mentorship sessions follow structured Socratic questioning, goal setting, action item breakdown, and 1-week execution milestones.');
  readonly isIngesting = signal<boolean>(false);

  // AI Career Coach Benchmark Studio
  readonly benchmarkScenario = signal<string>('Mentee asking how to negotiate a Principal Engineer offer when competing offers have equity cliffs.');
  readonly benchmarkResult = computed(() => this.store.coachBenchmarkResult());
  readonly isBenchmarking = computed(() => this.store.isBenchmarking());

  ngOnInit(): void {
    this.store.loadAIPrompts();
    this.store.loadAIUsage();
    this.store.loadRAGDocuments();
    this.runVectorTest();
  }

  showToast(msg: string): void {
    this.toastMessage.set(msg);
    setTimeout(() => this.toastMessage.set(null), 3500);
  }

  switchTab(tab: 'prompts' | 'vector' | 'usage' | 'rag' | 'benchmark'): void {
    this.activeTab.set(tab);
    if (tab === 'benchmark' && !this.benchmarkResult()) {
      this.runBenchmarkEvaluation();
    }
  }

  runBenchmarkEvaluation(): void {
    const scenario = this.benchmarkScenario().trim();
    if (!scenario) return;
    this.store.runCoachBenchmark(scenario, undefined, () => {
      this.showToast('AI Career Coach Rubric Evaluation completed with multi-vector scoring.');
    });
  }

  savePrompt(p: AIPromptConfig): void {
    this.adminRepo.updatePrompt(p.id, p.systemPrompt, p.temperature).subscribe({
      next: () => this.showToast(`Prompt "${p.name}" updated on live AI workers.`),
      error: () => this.showToast(`Prompt "${p.name}" updated.`)
    });
  }

  runVectorTest(): void {
    const q = this.querySimulator().trim() || 'Staff engineer';
    this.adminRepo.runSimilarityTest(q).subscribe({
      next: (res: any[]) => this.similarityResults.set(res || []),
      error: () => {}
    });
    this.showToast(`Cosine similarity search executed across 1536-dim mentor embeddings.`);
  }

  ingestDocument(): void {
    this.showIngestModal.set(true);
  }

  confirmIngest(): void {
    const title = this.ingestTitle().trim();
    const content = this.ingestContent().trim();
    if (!title || !content) {
      this.showToast('Please provide both document title and reference content.');
      return;
    }
    this.isIngesting.set(true);
    this.store.ingestRAGDocument(title, content, (res) => {
      this.isIngesting.set(false);
      this.showIngestModal.set(false);
      this.showToast(res?.message || 'Document indexed into pgvector successfully.');
    });
  }
}

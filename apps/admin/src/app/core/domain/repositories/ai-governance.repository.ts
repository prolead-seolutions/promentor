import { Observable } from 'rxjs';
import { AIPromptConfig, AITokenUsage } from '../models';

export abstract class AiGovernanceRepository {
  abstract getPrompts(): Observable<AIPromptConfig[]>;
  abstract updatePrompt(id: string, systemPrompt: string, temperature: number): Observable<{ success: boolean; message: string }>;
  abstract getUsage(): Observable<AITokenUsage[]>;
  abstract runSimilarityTest(query: string): Observable<Array<{ mentor: string; cosine_distance: number; match_confidence: string; tags: string[] }>>;
}

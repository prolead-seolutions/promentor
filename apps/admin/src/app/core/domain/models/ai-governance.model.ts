export interface AIPromptConfig {
  id: string;
  name: string;
  modelName: string;
  temperature: number;
  systemPrompt: string;
  maxTokens: number;
  isActive: boolean;
}

export interface AITokenUsage {
  model: string;
  inputTokens: number;
  outputTokens: number;
  totalCostUsd: number;
}

export interface RAGDocument {
  id: string;
  title: string;
  chunks: number;
  embedding_status: string;
  model: string;
  uploaded_at: string;
}

export interface RubricDimension {
  dimension: string;
  score: number;
  weight: number;
  rationale: string;
}

export interface AICoachBenchmarkResult {
  scenario: string;
  passed: boolean;
  overall_score: number;
  rubric: RubricDimension[];
  coach_reply: string;
  evaluated_at: string;
}

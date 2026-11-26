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

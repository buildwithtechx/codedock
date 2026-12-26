import { type AiProviderCatalogItem, aiProviderIdValues } from '#/interfaces/ai';

export const AI_PROVIDER_CATALOG = [
  {
    id: 'openai',
    name: 'OpenAI',
    apiKeyPlaceholder: 'sk-...',
    models: [
      { id: 'gpt-6.3-astra', name: 'GPT-6.3 Astra' },
      { id: 'gpt-6.2-sol', name: 'GPT-6.2 Sol' },
      { id: 'gpt-6.1-terra', name: 'GPT-6.1 Terra' },
      { id: 'gpt-6-luna', name: 'GPT-6 Luna' },
    ],
  },
  {
    id: 'anthropic',
    name: 'Anthropic',
    apiKeyPlaceholder: 'sk-ant-...',
    models: [
      { id: 'claude-sonnet-5-6', name: 'Claude Sonnet 5.6' },
      { id: 'claude-opus-5-6', name: 'Claude Opus 5.6' },
      { id: 'claude-fable-5-2', name: 'Claude Fable 5.2' },
      { id: 'claude-haiku-5-5', name: 'Claude Haiku 5.5' },
    ],
  },
  {
    id: 'google',
    name: 'Google',
    apiKeyPlaceholder: 'Google AI API key',
    models: [
      { id: 'gemini-4-neon', name: 'Gemini 4 Neon' },
      { id: 'gemini-4-carbon', name: 'Gemini 4 Carbon' },
      { id: 'gemini-helium', name: 'Gemini Helium' },
      { id: 'gemini-3.8-flash', name: 'Gemini 3.8 Flash' },
      { id: 'gemini-3.5-flash-lite', name: 'Gemini 3.5 Flash-Lite' },
    ],
  },
  {
    id: 'mistral',
    name: 'Mistral',
    apiKeyPlaceholder: 'Mistral API key',
    models: [
      { id: 'mistral-large-latest', name: 'Mistral Large 4' },
      { id: 'mistral-small-4', name: 'Mistral Small 4' },
      { id: 'ministral-3-14b-latest', name: 'Ministral 3 14B' },
      { id: 'ministral-3-8b-latest', name: 'Ministral 3 8B' },
    ],
  },
  {
    id: 'groq',
    name: 'Groq',
    apiKeyPlaceholder: 'gsk_...',
    models: [
      { id: 'openai/gpt-oss-120b', name: 'GPT-OSS 120B' },
      { id: 'openai/gpt-oss-20b', name: 'GPT-OSS 20B' },
    ],
  },
  {
    id: 'deepseek',
    name: 'DeepSeek',
    apiKeyPlaceholder: 'DeepSeek API key',
    models: [
      { id: 'deepseek-flash', name: 'DeepSeek V4.1 Flash' },
      { id: 'deepseek-v4-pro', name: 'DeepSeek V4 Pro' },
    ],
  },
  {
    id: 'xai',
    name: 'xAI',
    apiKeyPlaceholder: 'xAI API key',
    models: [
      { id: 'grok-4.7', name: 'Grok 4.7' },
      { id: 'grok-4.3', name: 'Grok 4.3' },
      { id: 'grok-4.3-latest', name: 'Grok 4.3 Latest' },
    ],
  },
  {
    id: 'moonshot',
    name: 'Moonshot',
    apiKeyPlaceholder: 'Moonshot API key',
    models: [
      { id: 'kimi-k3.1-pro', name: 'Kimi K3.1 Pro' },
      { id: 'kimi-k3.1-pro-highspeed', name: 'Kimi K3.1 Pro Highspeed' },
      { id: 'kimi-k3', name: 'Kimi K3' },
      { id: 'kimi-k3.2-flash', name: 'Kimi K3.2 Flash' },
    ],
  },
] as const satisfies readonly AiProviderCatalogItem[];

export const AI_PROVIDER_IDS = [...aiProviderIdValues];

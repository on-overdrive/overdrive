import { describe, expect, it } from 'vitest';
import { friendlyModelName } from './model-names';

describe('friendlyModelName', () => {
  it.each([
    ['claude-opus-5-6', 'Opus 5.6'],
    ['claude-opus-4-8', 'Opus 4.8'],
    ['claude-opus-5-5', 'Opus 5.5'],
    ['claude-sonnet-5-5', 'Sonnet 5.5'],
    ['claude-haiku-5-5', 'Haiku 5.5'],
    ['claude-fable-5-2', 'Fable 5.2'],
    ['claude-opus-4-1-20250805', 'Opus 4.1'],
    ['claude-sonnet-4-20250514', 'Sonnet 4'],
    ['claude-3-5-sonnet-20241022', 'Sonnet 3.5'],
    ['anthropic/claude-sonnet-5-5', 'Sonnet 5.5'],
    ['opus', 'Opus'],
    ['sonnet[1m]', 'Sonnet (1M)'],
    ['opusplan', 'Opus Plan'],
    ['gpt-5', 'GPT-5'],
    ['gpt-5-codex', 'GPT-5 Codex'],
    ['gpt-5.1-codex-max', 'GPT-5.1 Codex Max'],
    ['openai/gpt-5-mini', 'GPT-5 Mini'],
    ['gpt-oss-120b', 'GPT-OSS 120B'],
    ['o3', 'o3'],
    ['o4-mini', 'o4-mini'],
    ['glm-5.2', 'GLM-5.2'],
    ['kimi-k3', 'Kimi-K3'],
    ['gemini-2.5-pro', 'Gemini-2.5 Pro'],
    ['Opus 4.1', 'Opus 4.1'],
    ['', ''],
  ])('names %s as %s', (model, name) => {
    expect(friendlyModelName(model)).toBe(name);
  });
});

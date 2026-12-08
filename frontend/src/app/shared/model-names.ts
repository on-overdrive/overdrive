/** Claude families, as their names read. */
const CLAUDE_FAMILIES: Record<string, string> = {
  opus: 'Opus',
  sonnet: 'Sonnet',
  haiku: 'Haiku',
  fable: 'Fable',
};

/** Aliases agents accept for a model, beyond a family alone. */
const ALIASES: Record<string, string> = {
  opusplan: 'Opus Plan',
  default: 'Default',
};

/** Words of model names written in capitals or a set case. */
const WORD_CASES: Record<string, string> = {
  gpt: 'GPT',
  glm: 'GLM',
  oss: 'OSS',
  ai: 'AI',
  codex: 'Codex',
  mini: 'Mini',
  nano: 'Nano',
  max: 'Max',
  pro: 'Pro',
  turbo: 'Turbo',
  flash: 'Flash',
  lite: 'Lite',
  high: 'High',
  low: 'Low',
};

// claude-opus-5-5, claude-opus-4-1-20250805, sonnet[1m], claude-fable-5-2
const CLAUDE_MODERN =
  /^(?:claude-)?(opus|sonnet|haiku|fable)(?:-(\d+)(?:[-.](\d{1,2}))?)?(?:-\d{8})?(\[1m\])?$/;
// claude-3-5-sonnet-20241022, claude-3-opus-20240229
const CLAUDE_LEGACY = /^claude-(\d+)(?:-(\d+))?-(opus|sonnet|haiku)(?:-\d{8})?$/;
// gpt-5, gpt-5-codex, gpt-5.1-codex-max, gpt-oss-120b
const GPT = /^gpt-(\d+(?:\.\d+)?|oss)(?:-(.+))?$/;
// gemini-2.5-pro, glm-5.2, kimi-k3
const GENERIC = /^[a-z][a-z0-9]*(?:[-_.][a-z0-9]+)+$/;

/**
 * The name of a model as people say it, such as "Opus 5.5" for
 * claude-opus-5-5 or "GPT-5 Codex" for gpt-5-codex. A provider prefix such
 * as "anthropic/" is dropped, a name already written for people is kept,
 * and an unknown identifier comes back as it is.
 */
export function friendlyModelName(model: string): string {
  const trimmed = model.trim();
  if (trimmed === '' || /\s/.test(trimmed)) {
    return trimmed;
  }
  const name = trimmed.includes('/') ? trimmed.slice(trimmed.lastIndexOf('/') + 1) : trimmed;
  const lower = name.toLowerCase();

  if (ALIASES[lower]) {
    return ALIASES[lower];
  }
  const modern = CLAUDE_MODERN.exec(lower);
  if (modern) {
    const [, family, major, minor, longContext] = modern;
    const version = major ? ` ${major}${minor ? '.' + minor : ''}` : '';
    return `${CLAUDE_FAMILIES[family]}${version}${longContext ? ' (1M)' : ''}`;
  }
  const legacy = CLAUDE_LEGACY.exec(lower);
  if (legacy) {
    const [, major, minor, family] = legacy;
    return `${CLAUDE_FAMILIES[family]} ${major}${minor ? '.' + minor : ''}`;
  }
  const gpt = GPT.exec(lower);
  if (gpt) {
    const [, version, rest] = gpt;
    const head = version === 'oss' ? 'GPT-OSS' : `GPT-${version}`;
    return rest ? `${head} ${words(rest)}` : head;
  }
  // OpenAI reasoning models keep their own spelling, such as o3 or o4-mini.
  if (/^o\d/.test(lower)) {
    return name;
  }
  if (GENERIC.test(lower)) {
    const [first, ...rest] = lower.split(/[-_]/);
    const head = WORD_CASES[first] ?? capitalize(first);
    // A version right after the name stays attached to it: GLM-5.2, Kimi-K3.
    return rest.length > 0 && /^[a-z]?\d/.test(rest[0])
      ? `${head}-${rest[0].toUpperCase()}${rest.length > 1 ? ' ' + words(rest.slice(1).join('-')) : ''}`
      : [head, ...rest.map(wordCase)].join(' ');
  }
  return name;
}

function words(text: string): string {
  return text.split(/[-_]/).map(wordCase).join(' ');
}

function wordCase(word: string): string {
  return WORD_CASES[word] ?? (/^\d/.test(word) ? word.toUpperCase() : capitalize(word));
}

function capitalize(word: string): string {
  return word.charAt(0).toUpperCase() + word.slice(1);
}

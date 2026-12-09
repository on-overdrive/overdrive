import { describe, expect, it } from 'vitest';
import { composeReviewMessage, type ReviewComment } from './review-message';

const comment = (overrides: Partial<ReviewComment>): ReviewComment => ({
  identifier: 'comment',
  path: 'src/a.ts',
  side: 'current',
  start: 1,
  end: 1,
  excerpt: 'const a = 1;',
  text: 'Why one?',
  ...overrides,
});

describe('composeReviewMessage', () => {
  it('lists the comments by file and line, with their code', () => {
    const message = composeReviewMessage([
      comment({ path: 'src/b.ts', start: 3, end: 3, excerpt: 'run();', text: ' Await it. ' }),
      comment({
        start: 10,
        end: 12,
        excerpt: 'if (a) {\n  b();\n}',
        text: 'Invert the condition.',
      }),
    ]);

    expect(message).toBe(
      [
        'Here is my review of your changes. Address each comment, then tell me briefly what you changed.',
        '1. src/a.ts:10-12\n```\nif (a) {\n  b();\n}\n```\nInvert the condition.',
        '2. src/b.ts:3\n```\nrun();\n```\nAwait it.',
      ].join('\n\n'),
    );
  });

  it('tells when a comment is about removed code', () => {
    const message = composeReviewMessage([comment({ side: 'base', start: 4, end: 4 })]);

    expect(message).toContain('1. src/a.ts:4 (removed code, as it was before your changes)');
  });

  it('names only the file for a comment on the whole file', () => {
    const message = composeReviewMessage([comment({ start: 0, end: 0, excerpt: '' })]);

    expect(message).toContain('1. src/a.ts\nWhy one?');
  });

  it('shortens long excerpts', () => {
    const excerpt = Array.from({ length: 20 }, (_, index) => `line ${index + 1}`).join('\n');
    const message = composeReviewMessage([comment({ start: 1, end: 20, excerpt })]);

    expect(message).toContain('line 12\n…\n```');
    expect(message).not.toContain('line 13');
  });
});

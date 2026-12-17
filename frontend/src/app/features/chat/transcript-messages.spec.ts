import { describe, expect, it } from 'vitest';
import type { Message } from '@backend/features/conversations';
import { compactionEnded, queuedText, saysSomething, textOf } from './transcript-messages';

function message(id: string, role: string, parts: { kind: string; text: string }[]): Message {
  return { id, role, time: '', parts } as unknown as Message;
}

describe('the messages of a transcript', () => {
  const answer = message('a', 'assistant', [
    { kind: 'reasoning', text: 'thinking' },
    { kind: 'text', text: 'Done.' },
    { kind: 'image', text: '' },
  ]);

  it('keeps the words of a message, or of a queued one without its images', () => {
    expect(textOf(answer)).toBe('Done.');
    expect(queuedText(answer)).toBe('thinking\nDone.');
  });

  it('tells an answer in words from tools and reasoning alone', () => {
    expect(saysSomething(answer)).toBe(true);
    expect(saysSomething(message('b', 'assistant', [{ kind: 'reasoning', text: 'x' }]))).toBe(
      false,
    );
    expect(saysSomething(message('c', 'user', []))).toBe(true);
  });

  it('notices a new compaction only', () => {
    const notice = message('n', 'notice', [{ kind: 'text', text: 'Conversation compacted' }]);

    expect(compactionEnded([answer], [answer, notice])).toBe(true);
    expect(compactionEnded([answer, notice], [answer, notice])).toBe(false);
  });
});

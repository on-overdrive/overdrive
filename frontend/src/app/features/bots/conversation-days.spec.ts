import { describe, expect, it } from 'vitest';
import type { Conversation } from '@backend/features/bots';
import { conversationDays } from './conversation-days';

function startedAt(title: string, date: Date): Conversation {
  return { title, startedAt: date.toISOString() } as unknown as Conversation;
}

describe('conversationDays', () => {
  const now = new Date(2026, 11, 12, 0, 30);

  it('groups by calendar day, not by hours elapsed', () => {
    const days = conversationDays(
      [
        startedAt('a', new Date(2026, 11, 12, 0, 10)),
        startedAt('b', new Date(2026, 11, 11, 23, 50)),
        startedAt('c', new Date(2026, 11, 11, 0, 5)),
        startedAt('d', new Date(2026, 11, 10, 23, 59)),
        startedAt('e', new Date(2026, 10, 1)),
      ],
      now,
    );
    expect(days.map((day) => [day.label, day.conversations.map(({ title }) => title)])).toEqual([
      ['Today', ['a']],
      ['Yesterday', ['b', 'c']],
      ['Earlier', ['d', 'e']],
    ]);
  });

  it('leaves out the days without a conversation', () => {
    expect(conversationDays([], now)).toEqual([]);
  });
});

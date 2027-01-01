import { describe, expect, it } from 'vitest';
import type { Conversation } from '@backend/features/bots';
import { conversationDays } from './conversation-days';

function dated(title: string, date: Date): Conversation {
  return { title, lastActivityAt: date.toISOString() } as unknown as Conversation;
}

describe('conversationDays', () => {
  const now = new Date(2026, 11, 12, 0, 30);

  it('groups by calendar day, not by hours elapsed', () => {
    const days = conversationDays(
      [
        dated('a', new Date(2026, 11, 12, 0, 10)),
        dated('b', new Date(2026, 11, 11, 23, 50)),
        dated('c', new Date(2026, 11, 11, 0, 5)),
        dated('d', new Date(2026, 11, 10, 23, 59)),
        dated('e', new Date(2026, 10, 1)),
      ],
      ({ lastActivityAt }) => lastActivityAt,
      now,
    );
    expect(days.map((day) => [day.label, day.conversations.map(({ title }) => title)])).toEqual([
      ['Today', ['a']],
      ['Yesterday', ['b', 'c']],
      ['Earlier', ['d', 'e']],
    ]);
  });

  it('leaves out the days without a conversation', () => {
    expect(conversationDays([], ({ lastActivityAt }) => lastActivityAt, now)).toEqual([]);
  });
});

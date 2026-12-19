import { describe, expect, it } from 'vitest';
import type { Conversation, Folder } from '@backend/features/bots';
import { arrangeConversations, sortConversations } from './conversation-arrangement';

function conversation(
  id: string,
  title: string,
  startedAt: string,
  lastActivityAt: string,
  rest = {},
) {
  return {
    terminalId: id,
    title,
    startedAt,
    lastActivityAt,
    pinned: false,
    folderId: '',
    ...rest,
  } as Conversation;
}

const conversations = [
  conversation('a', 'Backups', '2026-01-01T10:00:00Z', '2026-01-05T10:00:00Z'),
  conversation('b', 'Deploy', '2026-01-03T10:00:00Z', '2026-01-03T11:00:00Z', { folderId: 'f' }),
  conversation('c', 'Alerts', '2026-01-02T10:00:00Z', '2026-01-02T12:00:00Z', {
    pinned: true,
    folderId: 'f',
  }),
];
const folders = [{ id: 'f', name: 'Servers' }] as Folder[];
const ids = (items: Conversation[]) => items.map((item) => item.terminalId);

describe('sortConversations', () => {
  it.each([
    ['activity', ['a', 'b', 'c']],
    ['created', ['b', 'c', 'a']],
    ['title', ['c', 'a', 'b']],
  ] as const)('sorts by %s', (sort, expected) => {
    expect(ids(sortConversations(conversations, sort))).toEqual(expected);
  });
});

describe('arrangeConversations', () => {
  it('puts the pinned first, then the folders, then the rest', () => {
    const arranged = arrangeConversations(conversations, folders, { sort: 'activity' });
    expect(ids(arranged.pinned)).toEqual(['c']);
    expect(ids(arranged.folders[0].conversations)).toEqual(['b']);
    expect(ids(arranged.others)).toEqual(['a']);
  });

  it('keeps the matches only, and hides the folders left empty', () => {
    const arranged = arrangeConversations(conversations, folders, {
      sort: 'activity',
      matches: new Set(['a']),
    });
    expect(arranged.folders).toEqual([]);
    expect(ids(arranged.others)).toEqual(['a']);
    expect(arranged.pinned).toEqual([]);
  });

  it('shows a conversation of a folder that is gone among the others', () => {
    const arranged = arrangeConversations(conversations, [], { sort: 'activity' });
    expect(ids(arranged.others)).toEqual(['a', 'b']);
  });
});

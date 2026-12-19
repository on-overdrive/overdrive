import { describe, expect, it } from 'vitest';
import type { Conversation } from '@backend/features/bots';
import {
  arrangeConversations,
  matchesQuery,
  moveToFolder,
  sortConversations,
  togglePinned,
  type ConversationOrganization,
} from './conversation-arrangement';

function conversation(id: string, title: string, startedAt: string, endedAt?: string) {
  return { terminalId: id, title, startedAt, endedAt: endedAt ?? null } as Conversation;
}

const conversations = [
  conversation('a', 'Backups', '2026-01-01T10:00:00Z', '2026-01-05T10:00:00Z'),
  conversation('b', 'Deploy', '2026-01-03T10:00:00Z'),
  conversation('c', 'Alerts', '2026-01-02T10:00:00Z', '2026-01-02T12:00:00Z'),
];
const empty: ConversationOrganization = { pinned: [], folders: [] };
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

describe('matchesQuery', () => {
  it('looks in the title and the excerpt, whatever the case', () => {
    expect(matchesQuery(conversations[0], 'BACK')).toBe(true);
    expect(matchesQuery(conversations[0], 'cron', 'ran the cron job')).toBe(true);
    expect(matchesQuery(conversations[0], 'nothing')).toBe(false);
  });
});

describe('arrangeConversations', () => {
  const organization: ConversationOrganization = {
    pinned: ['c'],
    folders: [{ id: 'f', name: 'Servers', collapsed: false, members: ['b', 'c'] }],
  };

  it('puts the pinned first, then the folders, then the rest', () => {
    const arranged = arrangeConversations(conversations, organization, {
      sort: 'activity',
      query: '',
    });
    expect(ids(arranged.pinned)).toEqual(['c']);
    expect(ids(arranged.folders[0].conversations)).toEqual(['b']);
    expect(ids(arranged.others)).toEqual(['a']);
  });

  it('keeps the matches only, and hides the folders left empty', () => {
    const arranged = arrangeConversations(conversations, organization, {
      sort: 'activity',
      query: 'back',
    });
    expect(arranged.folders).toEqual([]);
    expect(ids(arranged.others)).toEqual(['a']);
  });

  it('finds a conversation by its excerpt', () => {
    const arranged = arrangeConversations(conversations, empty, {
      sort: 'title',
      query: 'rsync',
      excerpts: { b: 'used rsync to copy' },
    });
    expect(ids(arranged.others)).toEqual(['b']);
  });
});

describe('organizing', () => {
  it('moves a conversation into a folder and out again', () => {
    const base = { ...empty, folders: [{ id: 'f', name: 'F', collapsed: false, members: [] }] };
    const inside = moveToFolder(base, 'a', 'f');
    expect(inside.folders[0].members).toEqual(['a']);
    expect(moveToFolder(inside, 'a', undefined).folders[0].members).toEqual([]);
  });

  it('pins and unpins', () => {
    const pinned = togglePinned(empty, 'a');
    expect(pinned.pinned).toEqual(['a']);
    expect(togglePinned(pinned, 'a').pinned).toEqual([]);
  });
});

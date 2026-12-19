import type { Conversation, Folder } from '@backend/features/bots';

/** How the conversations of a bot are sorted. */
export type ConversationSort = 'activity' | 'created' | 'title';

/** What the list shows: pinned conversations, folders, then the others. */
export interface ConversationArrangement {
  pinned: Conversation[];
  folders: { folder: Folder; conversations: Conversation[] }[];
  others: Conversation[];
}

const time = (date: string | null): number => (date ? new Date(date).getTime() : 0);

/** Sorts conversations, the newest first; titles in alphabetical order. */
export function sortConversations(
  conversations: readonly Conversation[],
  sort: ConversationSort,
): Conversation[] {
  const compare: Record<ConversationSort, (first: Conversation, second: Conversation) => number> = {
    activity: (first, second) => time(second.lastActivityAt) - time(first.lastActivityAt),
    created: (first, second) => time(second.startedAt) - time(first.startedAt),
    title: (first, second) => first.title.localeCompare(second.title),
  };
  return [...conversations].sort(compare[sort]);
}

/**
 * Lays the conversations out: the pinned ones first, then each folder with its
 * conversations, then the rest. With the matches of a search, only those show,
 * and no folder left empty by it.
 */
export function arrangeConversations(
  conversations: readonly Conversation[],
  folders: readonly Folder[],
  options: { sort: ConversationSort; matches?: ReadonlySet<string> },
): ConversationArrangement {
  const shown = sortConversations(conversations, options.sort).filter(
    (conversation) => !options.matches || options.matches.has(conversation.terminalId),
  );
  const known = new Set(folders.map((folder) => folder.id));
  return {
    pinned: shown.filter((conversation) => conversation.pinned),
    folders: folders
      .map((folder) => ({
        folder,
        conversations: shown.filter(
          (conversation) => !conversation.pinned && conversation.folderId === folder.id,
        ),
      }))
      .filter((entry) => !options.matches || entry.conversations.length > 0),
    others: shown.filter(
      (conversation) =>
        !conversation.pinned && (!conversation.folderId || !known.has(conversation.folderId)),
    ),
  };
}

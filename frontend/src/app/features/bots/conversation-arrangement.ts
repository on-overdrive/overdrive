import type { Conversation } from '@backend/features/bots';

/** How the conversations of a bot are sorted. */
export type ConversationSort = 'activity' | 'created' | 'title';

/** What the user did to organise the conversations of a bot. */
export interface ConversationOrganization {
  /** The terminal ids of the pinned conversations, in order. */
  pinned: string[];
  /** The folders, in order. */
  folders: ConversationFolder[];
}

/** A folder of conversations. */
export interface ConversationFolder {
  id: string;
  name: string;
  collapsed: boolean;
  /** The terminal ids of the conversations in it. */
  members: string[];
}

/** What the list shows: pinned conversations, folders, then the others. */
export interface ConversationArrangement {
  pinned: Conversation[];
  folders: { folder: ConversationFolder; conversations: Conversation[] }[];
  others: Conversation[];
}

/** The time of the latest activity of a conversation: its end, else its start. */
function activityOf(conversation: Conversation): number {
  return new Date(conversation.endedAt ?? conversation.startedAt).getTime();
}

/** Sorts conversations, the newest first; titles in alphabetical order. */
export function sortConversations(
  conversations: readonly Conversation[],
  sort: ConversationSort,
): Conversation[] {
  const compare: Record<ConversationSort, (first: Conversation, second: Conversation) => number> = {
    activity: (first, second) => activityOf(second) - activityOf(first),
    created: (first, second) =>
      new Date(second.startedAt).getTime() - new Date(first.startedAt).getTime(),
    title: (first, second) => first.title.localeCompare(second.title),
  };
  return [...conversations].sort(compare[sort]);
}

/** Whether a conversation matches what is typed: by its title or its excerpt. */
export function matchesQuery(conversation: Conversation, query: string, excerpt = ''): boolean {
  const wanted = query.trim().toLowerCase();
  return (
    wanted === '' ||
    conversation.title.toLowerCase().includes(wanted) ||
    excerpt.toLowerCase().includes(wanted)
  );
}

/**
 * Lays the conversations out: the pinned ones first, then each folder with its
 * conversations, then the rest. A search shows the matches only, and no folder
 * left empty by it.
 */
export function arrangeConversations(
  conversations: readonly Conversation[],
  organization: ConversationOrganization,
  options: { sort: ConversationSort; query: string; excerpts?: Record<string, string> },
): ConversationArrangement {
  const searching = options.query.trim() !== '';
  const sorted = sortConversations(conversations, options.sort).filter((conversation) =>
    matchesQuery(conversation, options.query, options.excerpts?.[conversation.terminalId]),
  );
  const byId = new Map(sorted.map((conversation) => [conversation.terminalId, conversation]));
  const pinned = organization.pinned.flatMap((id) => byId.get(id) ?? []);
  const pinnedIds = new Set(organization.pinned);
  const placed = new Set<string>();
  const folders = organization.folders
    .map((folder) => {
      const members = new Set(folder.members);
      const inside = sorted.filter(
        (conversation) =>
          members.has(conversation.terminalId) && !pinnedIds.has(conversation.terminalId),
      );
      inside.forEach((conversation) => placed.add(conversation.terminalId));
      return { folder, conversations: inside };
    })
    .filter((entry) => !searching || entry.conversations.length > 0);
  const others = sorted.filter(
    (conversation) =>
      !pinnedIds.has(conversation.terminalId) && !placed.has(conversation.terminalId),
  );
  return { pinned, folders, others };
}

/** The organization with a conversation moved into a folder, or out of any when none is given. */
export function moveToFolder(
  organization: ConversationOrganization,
  terminalId: string,
  folderId: string | undefined,
): ConversationOrganization {
  return {
    ...organization,
    folders: organization.folders.map((folder) => {
      const others = folder.members.filter((member) => member !== terminalId);
      return { ...folder, members: folder.id === folderId ? [...others, terminalId] : others };
    }),
  };
}

/** The organization with a conversation pinned or unpinned. */
export function togglePinned(
  organization: ConversationOrganization,
  terminalId: string,
): ConversationOrganization {
  const pinned = organization.pinned.includes(terminalId);
  return {
    ...organization,
    pinned: pinned
      ? organization.pinned.filter((id) => id !== terminalId)
      : [...organization.pinned, terminalId],
  };
}

import { moveNextTo, type DropPlace } from '@core/workspace/bot-order';
import type { ConversationOrganization } from './conversation-arrangement';

/** Adds an empty folder, last. */
export function addFolder(
  organization: ConversationOrganization,
  id: string,
  name: string,
): ConversationOrganization {
  return {
    ...organization,
    folders: [...organization.folders, { id, name, collapsed: false, members: [] }],
  };
}

export function renameFolder(
  organization: ConversationOrganization,
  id: string,
  name: string,
): ConversationOrganization {
  return {
    ...organization,
    folders: organization.folders.map((folder) =>
      folder.id === id ? { ...folder, name } : folder,
    ),
  };
}

/** Deletes a folder: its conversations go back out of any folder. */
export function removeFolder(
  organization: ConversationOrganization,
  id: string,
): ConversationOrganization {
  return { ...organization, folders: organization.folders.filter((folder) => folder.id !== id) };
}

export function toggleCollapsed(
  organization: ConversationOrganization,
  id: string,
): ConversationOrganization {
  return {
    ...organization,
    folders: organization.folders.map((folder) =>
      folder.id === id ? { ...folder, collapsed: !folder.collapsed } : folder,
    ),
  };
}

/** Moves a folder next to another. */
export function reorderFolder(
  organization: ConversationOrganization,
  id: string,
  target: string,
  place: DropPlace,
): ConversationOrganization {
  const order = moveNextTo(
    organization.folders.map((folder) => folder.id),
    id,
    target,
    place,
  );
  return {
    ...organization,
    folders: order.flatMap(
      (folderId) => organization.folders.find((folder) => folder.id === folderId) ?? [],
    ),
  };
}

/** Forgets the conversations that no longer exist, from the pins and the folders. */
export function forgetConversations(
  organization: ConversationOrganization,
  existing: ReadonlySet<string>,
): ConversationOrganization {
  return {
    pinned: organization.pinned.filter((id) => existing.has(id)),
    folders: organization.folders.map((folder) => ({
      ...folder,
      members: folder.members.filter((id) => existing.has(id)),
    })),
  };
}

import { describe, expect, it } from 'vitest';
import type { ConversationOrganization } from './conversation-arrangement';
import {
  addFolder,
  forgetConversations,
  removeFolder,
  renameFolder,
  reorderFolder,
  toggleCollapsed,
} from './conversation-folders';

const start: ConversationOrganization = { pinned: ['x'], folders: [] };

describe('folders of conversations', () => {
  const two = addFolder(addFolder(start, 'one', 'One'), 'two', 'Two');

  it('adds, renames, collapses and removes', () => {
    expect(two.folders.map((folder) => folder.name)).toEqual(['One', 'Two']);
    expect(renameFolder(two, 'one', 'Uno').folders[0].name).toBe('Uno');
    expect(toggleCollapsed(two, 'two').folders[1].collapsed).toBe(true);
    expect(removeFolder(two, 'one').folders.map((folder) => folder.id)).toEqual(['two']);
  });

  it('reorders the folders', () => {
    expect(reorderFolder(two, 'two', 'one', 'before').folders.map((folder) => folder.id)).toEqual([
      'two',
      'one',
    ]);
  });

  it('forgets the conversations that are gone', () => {
    const filled = { pinned: ['a', 'b'], folders: [{ ...two.folders[0], members: ['a', 'b'] }] };
    const kept = forgetConversations(filled, new Set(['a']));
    expect(kept.pinned).toEqual(['a']);
    expect(kept.folders[0].members).toEqual(['a']);
  });
});

import { Injectable, signal } from '@angular/core';
import type { DropPlace } from '@core/workspace/bot-order';
import {
  moveToFolder,
  togglePinned,
  type ConversationOrganization,
  type ConversationSort,
} from './conversation-arrangement';
import {
  addFolder,
  forgetConversations,
  removeFolder,
  renameFolder,
  reorderFolder,
  toggleCollapsed,
} from './conversation-folders';

const STORAGE_KEY = 'overdrive.bot-conversations';
const NO_ORGANIZATION: ConversationOrganization = { pinned: [], folders: [] };

/**
 * How the conversations of each bot are pinned, put in folders and sorted.
 *
 * TEMPORARY: kept on this computer until the backend keeps it with the bots.
 */
@Injectable({ providedIn: 'root' })
export class ConversationOrganizerStore {
  private readonly all = signal<Record<string, ConversationOrganization>>(read());
  readonly sort = signal<ConversationSort>('activity');
  /** The conversation being dragged into a folder, by its terminal id. */
  readonly dragging = signal<string | undefined>(undefined);
  private nextFolder = 1;

  organizationOf(botId: string): ConversationOrganization {
    return this.all()[botId] ?? NO_ORGANIZATION;
  }

  togglePin(botId: string, terminalId: string): void {
    this.change(botId, togglePinned(this.organizationOf(botId), terminalId));
  }

  newFolder(botId: string, name: string): string {
    const id = `folder-${Date.now()}-${this.nextFolder++}`;
    this.change(botId, addFolder(this.organizationOf(botId), id, name));
    return id;
  }

  renameFolder(botId: string, folderId: string, name: string): void {
    this.change(botId, renameFolder(this.organizationOf(botId), folderId, name));
  }

  deleteFolder(botId: string, folderId: string): void {
    this.change(botId, removeFolder(this.organizationOf(botId), folderId));
  }

  toggleCollapsed(botId: string, folderId: string): void {
    this.change(botId, toggleCollapsed(this.organizationOf(botId), folderId));
  }

  move(botId: string, terminalId: string, folderId: string | undefined): void {
    this.change(botId, moveToFolder(this.organizationOf(botId), terminalId, folderId));
  }

  reorderFolder(botId: string, folderId: string, target: string, place: DropPlace): void {
    this.change(botId, reorderFolder(this.organizationOf(botId), folderId, target, place));
  }

  /** Forgets the pins and folder places of conversations that no longer exist. */
  forget(botId: string, existing: ReadonlySet<string>): void {
    const before = this.organizationOf(botId);
    const after = forgetConversations(before, existing);
    if (JSON.stringify(before) !== JSON.stringify(after)) {
      this.change(botId, after);
    }
  }

  private change(botId: string, organization: ConversationOrganization): void {
    this.all.update((all) => ({ ...all, [botId]: organization }));
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(this.all()));
    } catch {
      // The organization applies to this session only.
    }
  }
}

function read(): Record<string, ConversationOrganization> {
  try {
    return JSON.parse(localStorage.getItem(STORAGE_KEY) ?? '{}') as Record<
      string,
      ConversationOrganization
    >;
  } catch {
    return {};
  }
}

import { Injectable, inject, signal } from '@angular/core';
import {
  Service as BotsService,
  type ConversationMatch,
  type Folder,
} from '@backend/features/bots';
import { ToastStore } from '@core/notifications/toast-store';
import { moveNextTo, type DropPlace } from '@core/workspace/bot-order';
import type { ConversationSort } from './conversation-arrangement';

const COLLAPSED_STORAGE_KEY = 'overdrive.bot-folders-collapsed';

/** The folders of the conversations of each bot, and what the user is doing with them. */
@Injectable({ providedIn: 'root' })
export class ConversationOrganizerStore {
  private readonly toasts = inject(ToastStore);
  private readonly all = signal<Record<string, Folder[]>>({});
  readonly sort = signal<ConversationSort>('activity');
  /** The conversation being dragged into a folder, by its terminal id. */
  readonly dragging = signal<string | undefined>(undefined);
  /** The folders the user folded; the backend does not keep it. */
  private readonly collapsed = signal<ReadonlySet<string>>(readCollapsed());

  foldersOf(botId: string): Folder[] {
    return this.all()[botId] ?? [];
  }

  isCollapsed(folderId: string): boolean {
    return this.collapsed().has(folderId);
  }

  toggleCollapsed(folderId: string): void {
    const next = new Set(this.collapsed());
    if (!next.delete(folderId)) {
      next.add(folderId);
    }
    this.collapsed.set(next);
    try {
      localStorage.setItem(COLLAPSED_STORAGE_KEY, JSON.stringify([...next]));
    } catch {
      // The folding applies to this session only.
    }
  }

  async load(botId: string): Promise<void> {
    try {
      const folders = (await BotsService.Folders(botId)) ?? [];
      this.all.update((all) => ({ ...all, [botId]: folders }));
    } catch {
      // The folders show again at the next change.
    }
  }

  /** The conversations of a bot that match a search, with an excerpt of each. */
  search(botId: string, query: string): Promise<ConversationMatch[]> {
    return BotsService.SearchConversations(botId, query).then((matches) => matches ?? []);
  }

  /** Creates a folder; returns its id, or nothing when it failed. */
  async createFolder(botId: string, name: string): Promise<string | undefined> {
    return this.run(botId, async () => (await BotsService.CreateFolder(botId, name)).id);
  }

  renameFolder(botId: string, folderId: string, name: string): Promise<unknown> {
    return this.run(botId, () => BotsService.RenameFolder(botId, folderId, name));
  }

  deleteFolder(botId: string, folderId: string): Promise<unknown> {
    return this.run(botId, () => BotsService.DeleteFolder(botId, folderId));
  }

  /** Drops a folder next to another. */
  reorderFolder(
    botId: string,
    folderId: string,
    target: string,
    place: DropPlace,
  ): Promise<unknown> {
    const ids = this.foldersOf(botId).map((folder) => folder.id);
    const position = moveNextTo(ids, folderId, target, place).indexOf(folderId);
    return this.run(botId, () => BotsService.MoveFolder(botId, folderId, position));
  }

  /** Moves a conversation into a folder; no folder takes it out of any. */
  moveConversation(
    botId: string,
    terminalId: string,
    folderId: string | undefined,
  ): Promise<unknown> {
    return this.run(botId, () => BotsService.MoveConversation(botId, terminalId, folderId ?? ''));
  }

  pinConversation(botId: string, terminalId: string, pinned: boolean): Promise<unknown> {
    return this.run(botId, () => BotsService.PinConversation(botId, terminalId, pinned));
  }

  private async run<Result>(
    botId: string,
    action: () => Promise<Result>,
  ): Promise<Result | undefined> {
    try {
      const result = await action();
      await this.load(botId);
      return result;
    } catch (error) {
      this.toasts.showFailure(error);
      return undefined;
    }
  }
}

function readCollapsed(): ReadonlySet<string> {
  try {
    return new Set(JSON.parse(localStorage.getItem(COLLAPSED_STORAGE_KEY) ?? '[]') as string[]);
  } catch {
    return new Set();
  }
}

import { Injectable, signal } from '@angular/core';
import type { Bot } from '@backend/features/bots';
import { arrangeBots, dropBot, togglePin, type BotOrdering, type DropPlace } from './bot-order';

const STORAGE_KEY = 'overdrive.bot-order';

/**
 * The order of the bots and the ones pinned.
 *
 * TEMPORARY: kept on this computer until the backend keeps it with the bots.
 */
@Injectable({ providedIn: 'root' })
export class BotOrderStore {
  readonly ordering = signal<BotOrdering>(read());
  /** The bot being dragged to a new place. */
  readonly dragging = signal<string | undefined>(undefined);

  arranged(bots: Bot[]): { pinned: Bot[]; others: Bot[] } {
    return arrangeBots(bots, this.ordering());
  }

  isPinned(botId: string): boolean {
    return this.ordering().pinned.includes(botId);
  }

  togglePin(botId: string): void {
    this.change(togglePin(this.ordering(), botId));
  }

  drop(botId: string, target: string, place: DropPlace): void {
    this.change(dropBot(this.ordering(), botId, target, place));
  }

  private change(ordering: BotOrdering): void {
    this.ordering.set(ordering);
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(ordering));
    } catch {
      // The order applies to this session only.
    }
  }
}

function read(): BotOrdering {
  try {
    const stored = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? '{}') as Partial<BotOrdering>;
    return { order: stored.order ?? [], pinned: stored.pinned ?? [] };
  } catch {
    return { order: [], pinned: [] };
  }
}

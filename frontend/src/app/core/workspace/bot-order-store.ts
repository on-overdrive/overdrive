import { Injectable, inject, signal } from '@angular/core';
import { Service as BotsService, type Bot } from '@backend/features/bots';
import { ToastStore } from '@core/notifications/toast-store';
import { beforeIdOf, type DropPlace } from './bot-order';
import { BotsStore } from './bots-store';

/** Pins the bots and puts them in the order the user drags them to. */
@Injectable({ providedIn: 'root' })
export class BotOrderStore {
  private readonly bots = inject(BotsStore);
  private readonly toasts = inject(ToastStore);
  /** The bot being dragged to a new place. */
  readonly dragging = signal<string | undefined>(undefined);

  /** The bots as the backend lists them: the pinned ones, then the others, each in its order. */
  arranged(bots: Bot[]): { pinned: Bot[]; others: Bot[] } {
    return {
      pinned: bots.filter((bot) => bot.pinned),
      others: bots.filter((bot) => !bot.pinned),
    };
  }

  isPinned(botId: string): boolean {
    return this.bots.find(botId)?.pinned ?? false;
  }

  async togglePin(botId: string): Promise<void> {
    await this.run(async () => BotsService.SetPinned(botId, !this.isPinned(botId)));
  }

  /** Drops a bot next to another: next to a pinned one it is pinned, next to another it is not. */
  async drop(botId: string, targetId: string, place: DropPlace): Promise<void> {
    const target = this.bots.find(targetId);
    if (!target || botId === targetId) {
      return;
    }
    await this.run(async () => {
      if (this.isPinned(botId) !== target.pinned) {
        await BotsService.SetPinned(botId, target.pinned);
      }
      const kind = this.arranged(this.bots.bots());
      const ids = (target.pinned ? kind.pinned : kind.others).map((bot) => bot.id);
      await BotsService.MoveBefore(botId, beforeIdOf(ids, botId, targetId, place));
    });
  }

  private async run(action: () => Promise<void>): Promise<void> {
    try {
      await action();
      await this.bots.refresh();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

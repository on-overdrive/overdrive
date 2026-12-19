import { Directive, computed, inject, input, signal } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import type { DropPlace } from '@core/workspace/bot-order';
import { BotOrderStore } from '@core/workspace/bot-order-store';
import { BotsStore } from '@core/workspace/bots-store';
import { I18nStore } from '@shared/i18n/i18n-store';

/** The line that shows where a dragged bot lands. */
const DROP_LINE = '0 2px 0 0 var(--color-accent)';

/**
 * Makes an element draggable to reorder the bots, and gives it a context menu
 * to pin the bot or to move it up or down, for those who do not drag.
 */
@Directive({
  selector: '[appBotReorder]',
  host: {
    draggable: 'true',
    '[class.dragged]': 'order.dragging() === botId()',
    '[style.box-shadow]': 'indicator()',
    '(dragstart)': 'start($event)',
    '(dragend)': 'order.dragging.set(undefined)',
    '(dragover)': 'over($event)',
    '(dragleave)': 'place.set(undefined)',
    '(drop)': 'drop($event)',
    '(contextmenu)': 'openMenu($event)',
  },
})
export class BotReorder {
  readonly botId = input.required<string>({ alias: 'appBotReorder' });

  protected readonly order = inject(BotOrderStore);
  private readonly bots = inject(BotsStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly i18n = inject(I18nStore);
  protected readonly place = signal<DropPlace | undefined>(undefined);
  protected readonly indicator = computed(() => {
    const place = this.place();
    if (!place) {
      return null;
    }
    return place === 'before' ? DROP_LINE.replace('0 2px', '0 -2px') : DROP_LINE;
  });

  protected start(event: DragEvent): void {
    this.order.dragging.set(this.botId());
    event.dataTransfer?.setData('text/plain', this.botId());
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = 'move';
    }
  }

  protected over(event: DragEvent): void {
    const dragged = this.order.dragging();
    if (!dragged || dragged === this.botId()) {
      return;
    }
    event.preventDefault();
    const box = (event.currentTarget as HTMLElement).getBoundingClientRect();
    this.place.set(event.clientY < box.top + box.height / 2 ? 'before' : 'after');
  }

  protected drop(event: DragEvent): void {
    const dragged = this.order.dragging();
    const place = this.place();
    this.place.set(undefined);
    this.order.dragging.set(undefined);
    if (dragged && place) {
      event.preventDefault();
      this.order.drop(dragged, this.botId(), place);
    }
  }

  protected openMenu(event: MouseEvent): void {
    const pinned = this.order.isPinned(this.botId());
    const { pinned: pinnedBots, others } = this.order.arranged(this.bots.bots());
    const group = (pinned ? pinnedBots : others).map((bot) => bot.id);
    const position = group.indexOf(this.botId());
    this.contextMenu.openAt(event, [
      {
        label: this.i18n.t(pinned ? 'Unpin' : 'Pin to the top'),
        icon: pinned ? 'unpin' : 'pin',
        run: () => this.order.togglePin(this.botId()),
      },
      {},
      {
        label: this.i18n.t('Move up'),
        icon: 'push',
        disabled: position <= 0,
        run: () => this.order.drop(this.botId(), group[position - 1], 'before'),
      },
      {
        label: this.i18n.t('Move down'),
        icon: 'pull',
        disabled: position < 0 || position >= group.length - 1,
        run: () => this.order.drop(this.botId(), group[position + 1], 'after'),
      },
    ]);
  }
}

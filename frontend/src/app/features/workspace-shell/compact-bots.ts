import { Component, inject } from '@angular/core';
import { TaskStatus } from '@backend/domain';
import { BotsStore } from '@core/workspace/bots-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { MOOD_LABELS } from '@features/bots/bot-list';
import { BotReorder } from '@features/bots/bot-reorder';
import { BotOrderStore } from '@core/workspace/bot-order-store';
import { BotPortrait } from '@features/bots/bot-portrait';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon';
import { StatusDot } from '@shared/status-dot';

/** The bots in the compact sidebar, each as its face. */
@Component({
  selector: 'app-compact-bots',
  imports: [TranslatePipe, BotReorder, BotPortrait, Icon, StatusDot],
  template: `
    <nav class="column" [attr.aria-label]="'Bots' | t">
      @for (
        bot of order.arranged(store.bots()).pinned.concat(order.arranged(store.bots()).others);
        track bot.id
      ) {
        <button
          type="button"
          class="tile"
          [appBotReorder]="bot.id"
          [class.selected]="bot.id === selection.botId()"
          [title]="bot.name + ' · ' + (moodLabels[store.moodOf(bot)] | t)"
          [attr.aria-label]="bot.name"
          (click)="selection.selectBot(bot.id)"
        >
          <app-bot-portrait [bot]="bot" [mood]="store.moodOf(bot)" [size]="28" />
          @if (store.statusOf(bot) !== idle) {
            <span class="badge">
              <app-status-dot
                [status]="store.statusOf(bot)"
                [label]="moodLabels[store.moodOf(bot)] | t"
              />
            </span>
          }
        </button>
      }
      <button
        type="button"
        class="tile"
        [class.selected]="selection.skillsOpen()"
        [title]="'Skills & tools' | t"
        [attr.aria-label]="'Skills & tools' | t"
        (click)="selection.openSkills()"
      >
        <app-icon name="toolbox" [size]="18" />
      </button>
    </nav>
  `,
  styleUrl: './compact-column.css',
})
export class CompactBots {
  protected readonly store = inject(BotsStore);
  protected readonly order = inject(BotOrderStore);
  protected readonly selection = inject(SelectionStore);
  protected readonly moodLabels = MOOD_LABELS;
  protected readonly idle = TaskStatus.TaskStatusIdle;
}

import { Component, inject } from '@angular/core';
import { TaskStatus } from '@backend/domain';
import { BotsStore } from '@core/workspace/bots-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { MOOD_LABELS } from '@features/bots/bot-list/bot-list';
import { BotReorder } from '@features/bots/bot-reorder';
import { BotOrderStore } from '@core/workspace/bot-order-store';
import { BotPortrait } from '@features/bots/bot-portrait';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { StatusDot } from '@shared/status-dot/status-dot';

/** The bots in the compact sidebar, each as its face. */
@Component({
  selector: 'app-compact-bots',
  imports: [TranslatePipe, BotReorder, BotPortrait, Icon, StatusDot],
  templateUrl: './compact-bots.html',
  styleUrl: '../compact-column.css',
})
export class CompactBots {
  protected readonly store = inject(BotsStore);
  protected readonly order = inject(BotOrderStore);
  protected readonly selection = inject(SelectionStore);
  protected readonly moodLabels = MOOD_LABELS;
  protected readonly idle = TaskStatus.TaskStatusIdle;
}

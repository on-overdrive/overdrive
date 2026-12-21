import { NgTemplateOutlet } from '@angular/common';
import { Component, computed, inject } from '@angular/core';
import type { Bot } from '@backend/features/bots';
import { AgentsStore } from '@core/workspace/agents-store';
import { BotOrderStore } from '@core/workspace/bot-order-store';
import { BotsStore } from '@core/workspace/bots-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { BotPortrait } from '../bot-portrait';
import { BotReorder } from '../bot-reorder';
import type { BotMood } from '@shared/bot-avatar-parts';
import { EmptyState } from '@shared/empty-state/empty-state';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { StatusDot } from '@shared/status-dot/status-dot';

/** What a face tells, in words, for the line under the name of a bot. */
export const MOOD_LABELS: Record<BotMood, string> = {
  idle: 'Awake',
  working: 'At work',
  waiting: 'Waiting for you',
  sleeping: 'Asleep',
  error: 'Something went wrong',
};

/** The bots in the sidebar, each with its face and what it does. */
@Component({
  selector: 'app-bot-list',
  imports: [TranslatePipe, NgTemplateOutlet, BotReorder, BotPortrait, EmptyState, Icon, StatusDot],
  templateUrl: './bot-list.html',
  styleUrl: './bot-list.css',
})
export class BotList {
  protected readonly store = inject(BotsStore);
  protected readonly selection = inject(SelectionStore);
  protected readonly agents = inject(AgentsStore);
  protected readonly order = inject(BotOrderStore);
  protected readonly arranged = computed(() => this.order.arranged(this.store.bots()));

  protected moodLabel(bot: Bot): string {
    return MOOD_LABELS[this.store.moodOf(bot)];
  }
}

import { NgTemplateOutlet } from '@angular/common';
import { Component, computed, inject } from '@angular/core';
import type { Bot } from '@backend/features/bots';
import { AgentsStore } from '@core/workspace/agents-store';
import { BotOrderStore } from '@core/workspace/bot-order-store';
import { BotsStore } from '@core/workspace/bots-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { BotPortrait } from './bot-portrait';
import { BotReorder } from './bot-reorder';
import type { BotMood } from '@shared/bot-avatar-parts';
import { EmptyState } from '@shared/empty-state';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { StatusDot } from '@shared/status-dot';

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
  template: `
    <ng-template #entry let-bot>
      <div class="entry" [appBotReorder]="bot.id">
        <button
          type="button"
          class="bot"
          [class.selected]="selection.botId() === bot.id"
          (click)="selection.selectBot(bot.id)"
        >
          <app-bot-portrait [bot]="bot" [mood]="store.moodOf(bot)" [size]="30" />
          <span class="text">
            <span class="name">{{ bot.name }}</span>
            <span class="details">
              {{ moodLabel(bot) | t }} · {{ agents.displayName(bot.providerIdentifier) }}
            </span>
          </span>
          <app-status-dot [status]="store.statusOf(bot)" [label]="moodLabel(bot) | t" />
        </button>
        <button
          type="button"
          class="pin"
          [class.pinned]="order.isPinned(bot.id)"
          [title]="(order.isPinned(bot.id) ? 'Unpin' : 'Pin to the top') | t"
          [attr.aria-label]="(order.isPinned(bot.id) ? 'Unpin' : 'Pin to the top') | t"
          (click)="order.togglePin(bot.id)"
        >
          <app-icon [name]="order.isPinned(bot.id) ? 'unpin' : 'pin'" [size]="12" />
        </button>
      </div>
    </ng-template>
    @if (arranged().pinned.length > 0) {
      <h2 class="label">{{ 'Pinned' | t }}</h2>
      @for (bot of arranged().pinned; track bot.id) {
        <ng-container *ngTemplateOutlet="entry; context: { $implicit: bot }" />
      }
      <h2 class="label">{{ 'Bots' | t }}</h2>
    }
    @for (bot of arranged().others; track bot.id) {
      <ng-container *ngTemplateOutlet="entry; context: { $implicit: bot }" />
    }
    @if (store.bots().length === 0 && store.loaded()) {
      <app-empty-state
        icon="bot"
        title="No bot yet"
        description="A bot is an agent with a personality and a memory of its own. Talk to it, let it plan tasks, reach your servers and work with other bots."
      >
        <button
          type="button"
          class="button primary small"
          (click)="selection.botIdForEditing.set('')"
        >
          <app-icon name="plus" [size]="12" />{{ 'New bot' | t }}
        </button>
      </app-empty-state>
    }
    <button
      type="button"
      class="skills"
      [class.selected]="selection.skillsOpen()"
      (click)="selection.openSkills()"
    >
      <app-icon name="toolbox" [size]="14" />{{ 'Skills & tools' | t }}
    </button>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
      padding: var(--space-2) var(--space-3);
      overflow-y: auto;
    }
    .entry {
      position: relative;
      border-radius: var(--radius-md);
    }
    .entry.dragged {
      opacity: 0.4;
    }
    .label {
      margin: var(--space-3) var(--space-4) var(--space-1);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 600;
    }
    .pin {
      position: absolute;
      inset-block-start: 50%;
      inset-inline-end: var(--space-3);
      display: grid;
      place-items: center;
      width: 22px;
      height: 22px;
      padding: 0;
      border: none;
      border-radius: var(--radius-sm);
      background: var(--color-surface-raised);
      box-shadow: 0 0 0 1px var(--color-border);
      color: var(--color-text-muted);
      cursor: pointer;
      opacity: 0;
      transform: translateY(-50%);
    }
    .entry:hover .pin,
    .pin:focus-visible {
      opacity: 1;
    }
    .pin.pinned {
      color: var(--color-accent);
    }
    .bot {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      width: 100%;
      padding: var(--space-3) var(--space-4);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text);
      text-align: left;
      cursor: pointer;
    }
    .bot:hover {
      background: var(--color-hover);
    }
    .bot.selected {
      background: var(--color-selection);
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      min-width: 0;
    }
    .name {
      overflow: hidden;
      color: var(--color-text-strong);
      font-weight: 600;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .details {
      overflow: hidden;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .skills {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      width: 100%;
      margin-top: auto;
      padding: var(--space-3) var(--space-4);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text-muted);
      text-align: left;
      cursor: pointer;
    }
    .skills:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    .skills.selected {
      background: var(--color-selection);
      color: var(--color-text-strong);
    }
    app-empty-state .button {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
    }
  `,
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

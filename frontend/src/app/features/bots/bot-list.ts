import { Component, inject } from '@angular/core';
import type { Bot } from '@backend/features/bots';
import { AgentsStore } from '@core/workspace/agents-store';
import { BotsStore } from '@core/workspace/bots-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { BotAvatar } from '@shared/bot-avatar';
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
  imports: [TranslatePipe, BotAvatar, EmptyState, Icon, StatusDot],
  template: `
    @for (bot of store.bots(); track bot.id) {
      <button
        type="button"
        class="bot"
        [class.selected]="selection.botId() === bot.id"
        (click)="selection.selectBot(bot.id)"
      >
        <app-bot-avatar
          [avatar]="bot.avatar"
          [name]="bot.name"
          [mood]="store.moodOf(bot)"
          [size]="30"
        />
        <span class="text">
          <span class="name">{{ bot.name }}</span>
          <span class="details">
            {{ moodLabel(bot) | t }} · {{ agents.displayName(bot.providerIdentifier) }}
          </span>
        </span>
        <app-status-dot [status]="store.statusOf(bot)" [label]="moodLabel(bot) | t" />
      </button>
    } @empty {
      @if (store.loaded()) {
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

  protected moodLabel(bot: Bot): string {
    return MOOD_LABELS[this.store.moodOf(bot)];
  }
}

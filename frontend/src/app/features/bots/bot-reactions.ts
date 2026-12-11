import { Component, DestroyRef, effect, inject, input, signal } from '@angular/core';
import type { BotActivityEvent } from '@backend/domain';
import { Service as BotsService, type Reaction } from '@backend/features/bots';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { Icon, type IconName } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The events a bot can react to, in words, with their icon. */
export const EVENT_LOOKS: Record<string, { icon: IconName; label: string }> = {
  'overdrive-started': { icon: 'play', label: 'When Overdrive opens' },
  'computer-woke': { icon: 'sun', label: 'When the computer wakes' },
};

/**
 * What a bot does on its own when an event happens: each reaction opens a
 * conversation with its prompt. Only the bot sets them, with `bot react`:
 * the user asks it in a conversation.
 */
@Component({
  selector: 'app-bot-reactions',
  imports: [Icon, TranslatePipe],
  template: `
    <h2>{{ 'Reactions' | t }}</h2>
    @if (reactions().length > 0) {
      <ul>
        @for (reaction of reactions(); track reaction.event) {
          <li [title]="reaction.prompt">
            <span class="icon"><app-icon [name]="lookOf(reaction.event).icon" [size]="13" /></span>
            <span class="text">
              <span class="label">{{ lookOf(reaction.event).label | t }}</span>
              <span class="prompt">{{ reaction.prompt }}</span>
            </span>
          </li>
        }
      </ul>
    } @else {
      <p class="hint">
        {{ 'Ask the bot to react when Overdrive opens or the computer wakes.' | t }}
      </p>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      padding-bottom: var(--space-4);
      border-bottom: 1px solid var(--color-border);
    }
    h2 {
      margin: 0;
      padding: var(--space-5) var(--space-6) var(--space-3);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 600;
      letter-spacing: 0.04em;
      text-transform: uppercase;
    }
    ul {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
      margin: 0;
      padding: 0 var(--space-4);
      list-style: none;
    }
    li {
      display: grid;
      grid-template-columns: 24px minmax(0, 1fr);
      gap: var(--space-3);
      align-items: center;
      padding: var(--space-2) var(--space-3);
      border-radius: var(--radius-md);
    }
    .icon {
      display: grid;
      place-items: center;
      width: 24px;
      height: 24px;
      border-radius: 50%;
      background: color-mix(in srgb, var(--color-accent) 16%, transparent);
      color: var(--color-accent);
    }
    .text {
      display: flex;
      flex-direction: column;
      min-width: 0;
    }
    .label {
      color: var(--color-text-strong);
      font-size: var(--text-sm);
    }
    .prompt {
      overflow: hidden;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .hint {
      margin: 0;
      padding: 0 var(--space-6);
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
  `,
})
export class BotReactions {
  readonly botId = input.required<string>();
  protected readonly reactions = signal<Reaction[]>([]);

  constructor() {
    effect(() => {
      void this.load(this.botId());
    });
    // The bot changes its reactions itself, which its activity tells.
    const stopListening = onRuntimeEvent<BotActivityEvent>('bots:activity', (event) => {
      if (event.botId === this.botId()) {
        void this.load(event.botId);
      }
    });
    inject(DestroyRef).onDestroy(stopListening);
  }

  protected lookOf(event: string): { icon: IconName; label: string } {
    return EVENT_LOOKS[event] ?? { icon: 'bell', label: event };
  }

  private async load(botId: string): Promise<void> {
    try {
      const reactions = (await BotsService.Reactions(botId)) ?? [];
      if (botId === this.botId()) {
        this.reactions.set(reactions);
      }
    } catch {
      // The reactions show again at the next change.
    }
  }
}

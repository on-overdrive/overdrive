import { Component, DestroyRef, computed, effect, inject, input, signal } from '@angular/core';
import type { BotActivityEvent } from '@backend/domain';
import { Service as BotsService, type Bot, type Reaction } from '@backend/features/bots';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { SchedulesStore } from '@features/schedules/schedules-store';
import { describeRecurrence } from '@features/schedules/schedule-times';
import { Icon, type IconName } from '@shared/icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The events a bot can react to, in words, with their icon. */
const EVENT_LOOKS: Record<string, { icon: IconName; label: string }> = {
  'overdrive-started': { icon: 'play', label: 'When Overdrive opens' },
  'computer-woke': { icon: 'sun', label: 'When the computer wakes' },
};

/** A trigger as it shows: what wakes the bot, and what it does then. */
interface Trigger {
  key: string;
  icon: IconName;
  label: string;
  values: Record<string, string>;
  prompt: string;
  paused: boolean;
}

/**
 * What wakes a bot on its own: the events it reacts to and the scheduled
 * tasks that run it. Only the bot sets them; the user asks it to.
 */
@Component({
  selector: 'app-bot-triggers',
  imports: [Icon, TranslatePipe],
  template: `
    @for (trigger of triggers(); track trigger.key) {
      <div class="trigger" [class.paused]="trigger.paused">
        <app-icon [name]="trigger.icon" [size]="14" />
        <div class="text">
          <span class="label"
            >{{ trigger.label | t: trigger.values }}
            @if (trigger.paused) {
              <span class="badge">{{ 'Paused' | t }}</span>
            }
          </span>
          <span class="prompt">{{ trigger.prompt }}</span>
        </div>
      </div>
    } @empty {
      <p class="hint">{{ 'Nothing wakes the bot on its own yet.' | t }}</p>
    }
    <p class="hint">
      {{
        'Ask the bot in a conversation to plan a task or to react when Overdrive opens or the computer wakes.'
          | t
      }}
    </p>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-2);
    }
    .trigger {
      display: grid;
      grid-template-columns: 16px minmax(0, 1fr);
      gap: var(--space-4);
      padding: var(--space-4);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      color: var(--color-accent);
    }
    .trigger.paused {
      color: var(--color-text-subtle);
    }
    .text {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
      min-width: 0;
    }
    .label {
      color: var(--color-text-strong);
      font-size: var(--text-sm);
      font-weight: 500;
    }
    .badge {
      margin-left: var(--space-2);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 400;
    }
    .prompt {
      display: -webkit-box;
      overflow: hidden;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      -webkit-box-orient: vertical;
      -webkit-line-clamp: 2;
    }
    .hint {
      margin: var(--space-2) 0 0;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
  `,
})
export class BotTriggers {
  readonly bot = input.required<Bot>();
  private readonly schedules = inject(SchedulesStore);
  private readonly i18n = inject(I18nStore);
  private readonly reactions = signal<Reaction[]>([]);

  protected readonly triggers = computed<Trigger[]>(() => [
    ...this.reactions().map((reaction) => {
      const look = EVENT_LOOKS[reaction.event] ?? {
        icon: 'bell' as IconName,
        label: reaction.event,
      };
      return {
        key: 'event:' + reaction.event,
        icon: look.icon,
        label: look.label,
        values: {},
        prompt: reaction.prompt,
        paused: false,
      };
    }),
    ...this.schedules
      .schedules()
      .filter((schedule) => schedule.projectId === this.bot().projectId)
      .map((schedule) => {
        const recurrence = describeRecurrence(schedule.recurrence, this.i18n.language());
        return {
          key: 'schedule:' + schedule.id,
          icon: 'clock' as IconName,
          label: recurrence.text,
          values: recurrence.values,
          prompt: schedule.title || schedule.prompt,
          paused: !schedule.enabled,
        };
      }),
  ]);

  constructor() {
    effect(() => {
      void this.load(this.bot().id);
    });
    // The bot changes its reactions itself, which its activity tells.
    const stopListening = onRuntimeEvent<BotActivityEvent>('bots:activity', (event) => {
      if (event.botId === this.bot().id) {
        void this.load(event.botId);
      }
    });
    inject(DestroyRef).onDestroy(stopListening);
  }

  private async load(botId: string): Promise<void> {
    try {
      const reactions = (await BotsService.Reactions(botId)) ?? [];
      if (botId === this.bot().id) {
        this.reactions.set(reactions);
      }
    } catch {
      // The triggers show again at the next change.
    }
  }
}

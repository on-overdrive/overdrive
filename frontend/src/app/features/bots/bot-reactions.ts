import { Component, DestroyRef, computed, effect, inject, input, signal } from '@angular/core';
import type { BotActivityEvent } from '@backend/domain';
import { Service as BotsService, type Reaction } from '@backend/features/bots';
import { ToastStore } from '@core/notifications/toast-store';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { Icon, type IconName } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The events a bot can react to, in words, with their icon. */
export const EVENT_LOOKS: Record<string, { icon: IconName; label: string }> = {
  'overdrive-started': { icon: 'play', label: 'When Overdrive opens' },
  'computer-woke': { icon: 'sun', label: 'When the computer wakes' },
};

/**
 * What a bot does on its own when an event happens: each reaction opens a
 * conversation with its prompt. The bot sets them too, with `bot react`.
 */
@Component({
  selector: 'app-bot-reactions',
  imports: [Icon, IconButton, SelectMenu, TranslatePipe],
  template: `
    <h2>{{ 'Reactions' | t }}</h2>
    <ul>
      @for (reaction of reactions(); track reaction.event) {
        <li [title]="reaction.prompt">
          <span class="icon"><app-icon [name]="lookOf(reaction.event).icon" [size]="13" /></span>
          <span class="text">
            <span class="label">{{ lookOf(reaction.event).label | t }}</span>
            <span class="prompt">{{ reaction.prompt }}</span>
          </span>
          <app-icon-button
            icon="close"
            label="Stop reacting"
            [size]="12"
            (pressed)="remove(reaction)"
          />
        </li>
      }
    </ul>
    @if (adding()) {
      <div class="form">
        <app-select-menu [label]="'Event' | t" [options]="eventOptions()" [(value)]="event" />
        <textarea
          class="text-input"
          rows="3"
          [placeholder]="'What should it do then?' | t"
          [value]="prompt()"
          (input)="prompt.set($any($event.target).value)"
        ></textarea>
        <div class="actions">
          <button type="button" class="button small" (click)="adding.set(false)">
            {{ 'Cancel' | t }}
          </button>
          <button
            type="button"
            class="button small primary"
            [disabled]="!prompt().trim() || !event()"
            (click)="save()"
          >
            {{ 'Save' | t }}
          </button>
        </div>
      </div>
    } @else if (eventOptions().length > 0) {
      <button type="button" class="add" (click)="startAdding()">
        <app-icon name="plus" [size]="12" />{{ 'Add a reaction' | t }}
      </button>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      padding-bottom: var(--space-3);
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
      grid-template-columns: 24px minmax(0, 1fr) auto;
      gap: var(--space-3);
      align-items: center;
      padding: var(--space-2) var(--space-3);
      border-radius: var(--radius-md);
    }
    li:hover {
      background: var(--color-hover);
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
    .add {
      display: inline-flex;
      align-items: center;
      align-self: flex-start;
      gap: var(--space-2);
      margin: var(--space-2) var(--space-6) 0;
      padding: 0;
      border: none;
      background: none;
      color: var(--color-accent);
      font-size: var(--text-sm);
      cursor: pointer;
    }
    .form {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
      margin: var(--space-2) var(--space-5) 0;
    }
    .form textarea {
      resize: vertical;
    }
    .actions {
      display: flex;
      justify-content: flex-end;
      gap: var(--space-3);
    }
  `,
})
export class BotReactions {
  readonly botId = input.required<string>();
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  protected readonly reactions = signal<Reaction[]>([]);
  protected readonly adding = signal(false);
  protected readonly event = signal('');
  protected readonly prompt = signal('');
  /** The events the bot does not react to yet. */
  protected readonly eventOptions = computed<SelectMenuOption<string>[]>(() =>
    Object.entries(EVENT_LOOKS)
      .filter(([event]) => !this.reactions().some((reaction) => reaction.event === event))
      .map(([event, look]) => ({ value: event, label: this.i18n.t(look.label) })),
  );

  constructor() {
    effect(() => {
      this.adding.set(false);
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

  protected startAdding(): void {
    this.event.set(this.eventOptions()[0]?.value ?? '');
    this.prompt.set('');
    this.adding.set(true);
  }

  protected async save(): Promise<void> {
    try {
      this.reactions.set(
        (await BotsService.SetReaction(this.botId(), this.event(), this.prompt())) ?? [],
      );
      this.adding.set(false);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async remove(reaction: Reaction): Promise<void> {
    try {
      this.reactions.set((await BotsService.RemoveReaction(this.botId(), reaction.event)) ?? []);
    } catch (error) {
      this.toasts.showFailure(error);
    }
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

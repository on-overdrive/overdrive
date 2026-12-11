import { Component, computed, inject, signal } from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { BotsStore } from '@core/workspace/bots-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { BotAvatar } from '@shared/bot-avatar';
import { BOT_COLORS, BOT_PARTS, faceOf, randomFace, type BotFace } from '@shared/bot-avatar-parts';
import { DialogFrame } from '@shared/dialog-frame';
import { Icon } from '@shared/icon';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';
import { BotActivity } from './bot-activity';
import { BotTriggers } from './bot-triggers';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

type Tab = 'profile' | 'triggers' | 'activity';

const TABS: SegmentOption<Tab>[] = [
  { value: 'profile', label: 'Profile', icon: 'bot' },
  { value: 'triggers', label: 'Triggers', icon: 'bell' },
  { value: 'activity', label: 'Activity', icon: 'clock' },
];

/**
 * Creates a bot or changes one: its name, agent, soul and face; for a bot
 * that exists, also what wakes it and what it did, with the tokens it used.
 */
@Component({
  selector: 'app-bot-editor-dialog',
  imports: [
    TranslatePipe,
    DialogFrame,
    BotAvatar,
    Icon,
    SelectMenu,
    SegmentedControl,
    BotTriggers,
    BotActivity,
  ],
  template: `
    <app-dialog-frame
      [title]="editing() ? 'Bot settings' : 'New bot'"
      [width]="editing() ? 560 : 480"
      (closed)="close()"
    >
      @if (editing(); as bot) {
        <app-segmented-control class="tabs" [options]="tabs" [(value)]="tab" />
        @if (tab() === 'triggers') {
          <app-bot-triggers [bot]="bot" />
        } @else if (tab() === 'activity') {
          <app-bot-activity [botId]="bot.id" />
        }
      }
      @if (!editing() || tab() === 'profile') {
        <div class="identity">
          <div class="face">
            <app-bot-avatar [avatar]="face()" [name]="name() || 'Bot'" [size]="104" />
            <button
              type="button"
              class="dice"
              [title]="'Another face' | t"
              [attr.aria-label]="'Another face' | t"
              (click)="face.set(randomFace())"
            >
              <app-icon name="refresh" [size]="14" />
            </button>
          </div>
          <input
            class="name"
            maxlength="40"
            placeholder="Atlas"
            [attr.aria-label]="'Name' | t"
            [value]="name()"
            (input)="name.set($any($event.target).value)"
          />
          <button
            type="button"
            class="link"
            [attr.aria-expanded]="customizing()"
            (click)="customizing.set(!customizing())"
          >
            {{ (customizing() ? 'Done' : 'Customize the face') | t }}
          </button>
        </div>

        @if (customizing()) {
          <div class="parts">
            @for (part of parts; track part.key) {
              <div class="part">
                <button
                  type="button"
                  class="step"
                  [attr.aria-label]="'Previous' | t"
                  (click)="cycle(part.key, part.choices, -1)"
                >
                  <app-icon name="chevronLeft" [size]="14" />
                </button>
                <span class="part-label">{{ part.label | t }}</span>
                <button
                  type="button"
                  class="step"
                  [attr.aria-label]="'Next' | t"
                  (click)="cycle(part.key, part.choices, 1)"
                >
                  <app-icon name="chevronRight" [size]="14" />
                </button>
              </div>
            }
            <div class="swatches" role="radiogroup" [attr.aria-label]="'Color' | t">
              @for (color of colors; track color) {
                <button
                  type="button"
                  role="radio"
                  class="swatch"
                  [style.background]="color"
                  [attr.aria-checked]="face().color === color"
                  [attr.aria-label]="color"
                  (click)="choose('color', color)"
                ></button>
              }
            </div>
          </div>
        }

        <div class="field">
          <span class="field-label">{{ 'Agent' | t }}</span>
          <app-select-menu [label]="'Agent' | t" [options]="agentOptions()" [(value)]="agent" />
        </div>

        <label class="field">
          <span class="field-label">{{ 'Personality' | t }}</span>
          <textarea
            class="text-input soul"
            [rows]="editing() ? 10 : 4"
            [placeholder]="
              'A calm ops bot who checks the servers every morning and only speaks up when something is off.'
                | t
            "
            [value]="soul()"
            (input)="soul.set($any($event.target).value)"
          ></textarea>
          <span class="field-hint">{{
            'Saved as soul.md; the bot reads it at the start of every conversation.' | t
          }}</span>
        </label>
      }

      <ng-container dialog-footer>
        @if (editing() && tab() !== 'profile') {
          <span class="spacer"></span>
          <button type="button" class="button" (click)="close()">{{ 'Close' | t }}</button>
        } @else {
          @if (editing()) {
            <button type="button" class="button danger" (click)="remove()">
              {{ 'Delete' | t }}
            </button>
          }
          <span class="spacer"></span>
          <button type="button" class="button" (click)="close()">{{ 'Cancel' | t }}</button>
          <button
            type="button"
            class="button primary"
            data-save
            [disabled]="saving() || !name().trim() || !agent()"
            (click)="save()"
          >
            {{ (editing() ? 'Save' : 'Create the bot') | t }}
          </button>
        }
      </ng-container>
    </app-dialog-frame>
  `,
  styles: `
    .tabs {
      align-self: flex-start;
      margin-bottom: var(--space-6);
    }
    .identity {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: var(--space-3);
      margin-bottom: var(--space-6);
    }
    .face {
      position: relative;
    }
    .dice {
      position: absolute;
      right: -6px;
      bottom: -2px;
      display: grid;
      place-items: center;
      width: 30px;
      height: 30px;
      border: 1px solid var(--color-border);
      border-radius: 50%;
      background: var(--color-surface-raised);
      color: var(--color-text-muted);
      box-shadow: var(--shadow-raised);
      cursor: pointer;
      transition: transform 0.2s ease;
    }
    .dice:hover {
      color: var(--color-text-strong);
      transform: rotate(90deg);
    }
    .name {
      width: 100%;
      padding: var(--space-2);
      border: none;
      border-bottom: 1px solid transparent;
      background: none;
      color: var(--color-text-strong);
      font-size: var(--text-xl, 20px);
      font-weight: 600;
      text-align: center;
      outline: none;
    }
    .name:hover,
    .name:focus {
      border-bottom-color: var(--color-border-strong);
    }
    .link {
      border: none;
      background: none;
      color: var(--color-accent);
      font-size: var(--text-sm);
      cursor: pointer;
    }
    .parts {
      display: grid;
      grid-template-columns: repeat(2, 1fr);
      gap: var(--space-3) var(--space-5);
      margin-bottom: var(--space-6);
      padding: var(--space-5);
      border-radius: var(--radius-md);
      background: var(--color-background);
    }
    .part {
      display: flex;
      align-items: center;
      gap: var(--space-2);
    }
    .part-label {
      flex: 1;
      color: var(--color-text);
      font-size: var(--text-sm);
      text-align: center;
    }
    .step {
      display: grid;
      place-items: center;
      width: 26px;
      height: 26px;
      border: 1px solid var(--color-border);
      border-radius: 50%;
      background: var(--color-surface);
      color: var(--color-text-muted);
      cursor: pointer;
    }
    .step:hover {
      color: var(--color-text-strong);
    }
    .swatches {
      display: flex;
      grid-column: 1 / -1;
      flex-wrap: wrap;
      justify-content: center;
      gap: var(--space-3);
      margin-top: var(--space-2);
    }
    .swatch {
      width: 22px;
      height: 22px;
      border: 2px solid transparent;
      border-radius: 50%;
      cursor: pointer;
    }
    .swatch[aria-checked='true'] {
      border-color: var(--color-text-strong);
      box-shadow: 0 0 0 2px var(--color-surface-raised) inset;
    }
    .field + .field {
      margin-top: var(--space-5);
    }
    .soul {
      line-height: 1.5;
      resize: vertical;
    }
    .spacer {
      flex: 1;
    }
  `,
})
export class BotEditorDialog {
  private readonly selection = inject(SelectionStore);
  private readonly store = inject(BotsStore);
  private readonly agents = inject(AgentsStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  private readonly confirmations = inject(ConfirmationStore);

  protected readonly parts = BOT_PARTS;
  protected readonly colors = BOT_COLORS;
  protected readonly randomFace = randomFace;
  /** The bot being changed; none for a new one. */
  protected readonly editing = computed(() =>
    this.store.find(this.selection.botIdForEditing() ?? ''),
  );
  protected readonly name = signal(this.editing()?.name ?? '');
  protected readonly agent = signal(
    this.editing()?.providerIdentifier || this.agents.defaultProvider(),
  );
  protected readonly face = signal<BotFace>(
    this.editing() ? faceOf(this.editing()!.avatar, this.editing()!.name) : randomFace(),
  );
  protected readonly soul = signal('');
  protected readonly saving = signal(false);
  protected readonly tabs = TABS;
  protected readonly tab = signal<Tab>('profile');
  /** Whether the parts of the face show, to choose them one by one. */
  protected readonly customizing = signal(false);

  protected readonly agentOptions = computed<SelectMenuOption<string>[]>(() =>
    this.agents.installed().map((agent) => ({ value: agent.identifier, label: agent.displayName })),
  );

  constructor() {
    const bot = this.editing();
    if (bot) {
      void this.store.soul(bot.id).then((soul) => this.soul.set(soul));
    }
  }

  /** Shows the next or the previous choice of a part. */
  protected cycle(key: keyof BotFace, choices: readonly string[], step: 1 | -1): void {
    const position = choices.indexOf(this.face()[key]);
    this.choose(key, choices[(position + step + choices.length) % choices.length]);
  }

  protected choose(key: keyof BotFace, choice: string): void {
    this.face.update((face) => ({ ...face, [key]: choice }));
  }

  protected async save(): Promise<void> {
    this.saving.set(true);
    const draft = {
      name: this.name().trim(),
      providerIdentifier: this.agent(),
      soul: this.soul(),
      avatar: this.face(),
    };
    try {
      const bot = this.editing();
      const saved = bot ? await this.store.update(bot.id, draft) : await this.store.create(draft);
      this.selection.selectBot(saved.id);
      this.close();
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.saving.set(false);
    }
  }

  protected async remove(): Promise<void> {
    const bot = this.editing();
    if (!bot) {
      return;
    }
    const confirmed = await this.confirm(bot.name);
    if (!confirmed) {
      return;
    }
    try {
      await this.store.remove(bot.id);
      if (this.selection.botId() === bot.id) {
        this.selection.selectBot('');
      }
      this.close();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  private confirm(name: string): Promise<boolean> {
    return this.confirmations.ask({
      title: this.i18n.t('Delete {name}?', { name }),
      message: this.i18n.t(
        'Its folder goes away with its soul and its memory. The conversations stay in the history of its agent.',
      ),
      confirmLabel: 'Delete',
      tone: 'danger',
    });
  }

  protected close(): void {
    this.selection.botIdForEditing.set(undefined);
  }
}

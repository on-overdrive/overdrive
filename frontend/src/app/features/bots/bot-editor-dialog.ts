import { Component, computed, inject, signal } from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { BotsStore } from '@core/workspace/bots-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { BotAvatar } from '@shared/bot-avatar';
import { faceOf, randomFace, type BotFace } from '@shared/bot-avatar-parts';
import { DialogFrame } from '@shared/dialog-frame';
import { Icon } from '@shared/icon';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';
import { BotActivity } from './bot-activity';
import { BotAppearanceEditor } from './bot-appearance-editor';
import { BotTriggers } from './bot-triggers';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

type Tab = 'profile' | 'appearance' | 'triggers' | 'activity';

/** What the user chooses, for a new bot too. */
const DRAFT_TABS: SegmentOption<Tab>[] = [
  { value: 'profile', label: 'Profile', icon: 'user' },
  { value: 'appearance', label: 'Appearance', icon: 'bot' },
];
/** What only a bot that exists has. */
const HISTORY_TABS: SegmentOption<Tab>[] = [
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
    BotAppearanceEditor,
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
      [width]="560"
      (closed)="close()"
    >
      <app-segmented-control [options]="tabs()" [(value)]="tab" />
      <div class="page">
        @switch (tab()) {
          @case ('appearance') {
            <app-bot-appearance-editor [(face)]="face" [name]="name() || 'Bot'" />
          }
          @case ('triggers') {
            @if (editing(); as bot) {
              <app-bot-triggers [bot]="bot" />
            }
          }
          @case ('activity') {
            @if (editing(); as bot) {
              <app-bot-activity [botId]="bot.id" />
            }
          }
          @default {
            <div class="identity">
              <button
                type="button"
                class="face"
                [title]="'Customize the face' | t"
                [attr.aria-label]="'Customize the face' | t"
                (click)="tab.set('appearance')"
              >
                <app-bot-avatar [avatar]="face()" [name]="name() || 'Bot'" [size]="72" />
                <span class="pencil"><app-icon name="edit" [size]="12" /></span>
              </button>
              <div class="fields">
                <label class="field">
                  <span class="field-label">{{ 'Name' | t }}</span>
                  <input
                    class="text-input"
                    maxlength="40"
                    placeholder="Atlas"
                    [value]="name()"
                    (input)="name.set($any($event.target).value)"
                  />
                </label>
                <div class="field">
                  <span class="field-label">{{ 'Agent' | t }}</span>
                  <app-select-menu
                    [label]="'Agent' | t"
                    [options]="agentOptions()"
                    [(value)]="agent"
                  />
                </div>
              </div>
            </div>

            <label class="field personality">
              <span class="section-title">{{ 'Personality' | t }}</span>
              <span class="field-hint">{{
                'Saved as soul.md; the bot reads it at the start of every conversation.' | t
              }}</span>
              <textarea
                class="text-input soul"
                [placeholder]="
                  'A calm ops bot who checks the servers every morning and only speaks up when something is off.'
                    | t
                "
                [value]="soul()"
                (input)="soul.set($any($event.target).value)"
              ></textarea>
            </label>
          }
        }
      </div>

      <ng-container dialog-footer>
        @if (editing()) {
          <button type="button" class="button remove" (click)="remove()">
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
      </ng-container>
    </app-dialog-frame>
  `,
  styles: `
    /* One height for every page, so that the dialog does not jump. */
    .page {
      display: flex;
      flex-direction: column;
      gap: var(--space-7);
      min-height: 390px;
      padding-top: var(--space-4);
    }
    .identity {
      display: flex;
      align-items: center;
      gap: var(--space-7);
    }
    .face {
      position: relative;
      display: grid;
      flex: none;
      place-items: center;
      width: 112px;
      height: 112px;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-background);
      cursor: pointer;
    }
    .face:hover {
      border-color: var(--color-border-strong);
    }
    .pencil {
      position: absolute;
      inset-inline-end: var(--space-3);
      bottom: var(--space-3);
      color: var(--color-text-subtle);
    }
    .face:hover .pencil {
      color: var(--color-text-strong);
    }
    .fields {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-5);
      min-width: 0;
    }
    .fields app-select-menu {
      width: 100%;
    }
    .personality {
      flex: 1;
    }
    .section-title {
      color: var(--color-text-strong);
      font-size: var(--text-base);
      font-weight: 600;
    }
    .soul {
      flex: 1;
      min-height: 180px;
      margin-top: var(--space-3);
      line-height: 1.5;
      resize: vertical;
    }
    /* Deleting stays apart from what the dialog is for. */
    .remove {
      border-color: transparent;
      background: none;
      color: var(--color-danger);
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
  protected readonly tabs = computed(() =>
    this.editing() ? [...DRAFT_TABS, ...HISTORY_TABS] : DRAFT_TABS,
  );
  protected readonly tab = signal<Tab>('profile');

  protected readonly agentOptions = computed<SelectMenuOption<string>[]>(() =>
    this.agents.installed().map((agent) => ({ value: agent.identifier, label: agent.displayName })),
  );

  constructor() {
    const bot = this.editing();
    if (bot) {
      void this.store.soul(bot.id).then((soul) => this.soul.set(soul));
    }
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

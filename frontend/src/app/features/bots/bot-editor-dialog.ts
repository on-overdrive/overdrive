import { Component, computed, inject, signal } from '@angular/core';
import type { Avatar } from '@backend/features/bots';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { BotsStore } from '@core/workspace/bots-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { BotAvatar } from '@shared/bot-avatar';
import { BOT_COLORS, BOT_PARTS, faceOf, randomFace, type BotFace } from '@shared/bot-avatar-parts';
import { DialogFrame } from '@shared/dialog-frame';
import { Icon } from '@shared/icon';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The soul a new bot starts from, for the user to fill in. */
function soulTemplate(name: string): string {
  return [
    `# ${name || 'My bot'}`,
    '',
    'Who you are in a sentence or two: your role and your character.',
    '',
    '## How you speak',
    '',
    '- ',
    '',
    '## What you care about',
    '',
    '- ',
    '',
    '## What you never do',
    '',
    '- ',
    '',
  ].join('\n');
}

/** Creates a bot or changes one: its name, agent, soul and face. */
@Component({
  selector: 'app-bot-editor-dialog',
  imports: [TranslatePipe, DialogFrame, BotAvatar, Icon, SelectMenu],
  template: `
    <app-dialog-frame
      [title]="editing() ? 'Edit the bot' : 'New bot'"
      [width]="640"
      (closed)="close()"
    >
      <div class="identity">
        <div class="face">
          <app-bot-avatar [avatar]="face()" [name]="name() || 'Bot'" [size]="88" />
          <button type="button" class="button small" (click)="face.set(randomFace())">
            <app-icon name="refresh" [size]="12" />{{ 'Another face' | t }}
          </button>
        </div>
        <div class="fields">
          <label class="field">
            <span class="field-label">{{ 'Name' | t }}</span>
            <input
              class="text-input"
              maxlength="40"
              [value]="name()"
              placeholder="Atlas"
              (input)="rename($any($event.target).value)"
            />
          </label>
          <div class="field">
            <span class="field-label">{{ 'Agent' | t }}</span>
            <app-select-menu [label]="'Agent' | t" [options]="agentOptions()" [(value)]="agent" />
          </div>
        </div>
      </div>

      <div class="parts">
        @for (part of parts; track part.key) {
          <div class="part">
            <span class="field-label">{{ part.label | t }}</span>
            <div class="choices" role="radiogroup" [attr.aria-label]="part.label | t">
              @for (choice of part.choices; track choice) {
                <button
                  type="button"
                  role="radio"
                  class="choice"
                  [attr.aria-checked]="face()[part.key] === choice"
                  [title]="choice"
                  (click)="choose(part.key, choice)"
                >
                  <app-bot-avatar
                    [avatar]="withPart(part.key, choice)"
                    [name]="name() || 'Bot'"
                    [size]="30"
                  />
                </button>
              }
            </div>
          </div>
        }
        <div class="part">
          <span class="field-label">{{ 'Color' | t }}</span>
          <div class="choices" role="radiogroup" [attr.aria-label]="'Color' | t">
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
      </div>

      <label class="field">
        <span class="field-label">soul.md</span>
        <textarea
          class="text-input soul"
          rows="12"
          spellcheck="false"
          [value]="soul()"
          (input)="soul.set($any($event.target).value)"
        ></textarea>
        <span class="field-hint">{{
          'Who the bot is: its role, its tone, what it cares about. It reads it at the start of every conversation.'
            | t
        }}</span>
      </label>

      <ng-container dialog-footer>
        @if (editing()) {
          <button type="button" class="button danger" (click)="remove()">
            {{ 'Delete the bot' | t }}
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
    .identity {
      display: flex;
      gap: var(--space-8);
      align-items: flex-start;
    }
    .face {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: var(--space-4);
    }
    .face .button {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
    }
    .fields {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-5);
    }
    .parts {
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
      margin: var(--space-6) 0;
    }
    .part {
      display: grid;
      grid-template-columns: 96px 1fr;
      align-items: center;
      gap: var(--space-4);
    }
    .choices {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-2);
    }
    .choice {
      display: inline-flex;
      padding: var(--space-2);
      border: 1px solid transparent;
      border-radius: var(--radius-md);
      background: none;
      cursor: pointer;
    }
    .choice:hover {
      background: var(--color-hover);
    }
    .choice[aria-checked='true'] {
      border-color: var(--color-accent);
      background: var(--color-selection);
    }
    .swatch {
      width: 24px;
      height: 24px;
      border: 2px solid transparent;
      border-radius: 50%;
      cursor: pointer;
    }
    .swatch[aria-checked='true'] {
      border-color: var(--color-text-strong);
      box-shadow: 0 0 0 2px var(--color-surface-raised) inset;
    }
    .soul {
      font-family: var(--font-mono, monospace);
      font-size: var(--text-sm);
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
  protected readonly soul = signal(this.editing() ? '' : soulTemplate(''));
  protected readonly saving = signal(false);
  /** Whether the user wrote in the soul, which then no longer follows the name. */
  private soulTouched = !!this.editing();

  protected readonly agentOptions = computed<SelectMenuOption<string>[]>(() =>
    this.agents.installed().map((agent) => ({ value: agent.identifier, label: agent.displayName })),
  );

  constructor() {
    const bot = this.editing();
    if (bot) {
      void this.store.soul(bot.id).then((soul) => this.soul.set(soul));
    }
  }

  protected rename(name: string): void {
    // The template of a new soul carries the name until the user writes in it.
    if (!this.soulTouched && this.soul() === soulTemplate(this.name())) {
      this.soul.set(soulTemplate(name.trim()));
    } else {
      this.soulTouched = true;
    }
    this.name.set(name);
  }

  protected withPart(key: keyof BotFace, choice: string): Avatar {
    return { ...this.face(), [key]: choice };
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

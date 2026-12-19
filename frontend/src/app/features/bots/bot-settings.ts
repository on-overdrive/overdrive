import { Component, computed, inject, signal } from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { BotsStore } from '@core/workspace/bots-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { BotAvatar } from '@shared/bot-avatar';
import { BotPortrait } from './bot-portrait';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button';
import { BotActivity } from './bot-activity';
import { BotAgentSection } from './bot-agent-section';
import { BotIdentitySection } from './bot-identity-section';
import { BotSettingsDraft } from './bot-settings-draft';
import {
  BotSettingsNavigation,
  DRAFT_SECTIONS,
  HISTORY_SECTIONS,
  type BotSection,
} from './bot-settings-navigation';
import { BotToolsSection } from './bot-tools-section';
import { BotTriggers } from './bot-triggers';

/**
 * The settings of a bot as a screen: sections on the left, the chosen one in
 * the middle, one bar to save. A new bot asks its name, face and agent first.
 */
@Component({
  selector: 'app-bot-settings',
  imports: [
    TranslatePipe,
    BotAvatar,
    BotPortrait,
    IconButton,
    BotSettingsNavigation,
    BotIdentitySection,
    BotAgentSection,
    BotToolsSection,
    BotTriggers,
    BotActivity,
  ],
  providers: [BotSettingsDraft],
  host: { '(document:keydown.escape)': 'closeOnEscape($event)' },
  template: `
    <header>
      <app-icon-button icon="chevronLeft" label="Back" (pressed)="close()" />
      @if (draft.bot(); as bot) {
        <app-bot-portrait [bot]="bot" [size]="28" />
      } @else {
        <app-bot-avatar [avatar]="draft.face()" [name]="draft.name() || 'Bot'" [size]="28" />
      }
      <h1>{{ (draft.bot() ? 'Bot settings' : 'New bot') | t }}</h1>
      @if (draft.bot(); as bot) {
        <span class="name">{{ bot.name }}</span>
      }
    </header>
    <div class="body">
      <app-bot-settings-navigation
        [entries]="entries()"
        [current]="section()"
        (picked)="section.set($event)"
      />
      <main>
        <div class="column">
          <h2>{{ title() | t }}</h2>
          @switch (section()) {
            @case ('agent') {
              <app-bot-agent-section />
            }
            @case ('tools') {
              <app-bot-tools-section />
            }
            @case ('triggers') {
              @if (draft.bot(); as bot) {
                <app-bot-triggers [bot]="bot" />
              }
            }
            @case ('activity') {
              @if (draft.bot(); as bot) {
                <app-bot-activity [botId]="bot.id" />
              }
            }
            @default {
              <app-bot-identity-section />
            }
          }
        </div>
      </main>
    </div>
    <footer>
      @if (draft.bot()) {
        <button type="button" class="button remove" (click)="remove()">
          {{ 'Delete' | t }}
        </button>
      }
      <span class="spacer"></span>
      <button type="button" class="button" (click)="close()">{{ 'Cancel' | t }}</button>
      <button
        type="button"
        class="button primary"
        [disabled]="draft.saving() || !draft.valid() || !draft.dirty()"
        (click)="save()"
      >
        {{ (draft.bot() ? 'Save' : 'Create the bot') | t }}
      </button>
    </footer>
  `,
  styleUrl: './bot-settings.css',
})
export class BotSettings {
  protected readonly draft = inject(BotSettingsDraft);
  private readonly selection = inject(SelectionStore);
  private readonly bots = inject(BotsStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  protected readonly section = signal<BotSection>('identity');
  protected readonly entries = computed(() =>
    this.draft.bot() ? [...DRAFT_SECTIONS, ...HISTORY_SECTIONS] : DRAFT_SECTIONS,
  );
  protected readonly title = computed(
    () => this.entries().find((entry) => entry.section === this.section())?.label ?? '',
  );

  protected async save(): Promise<void> {
    const created = !this.draft.bot();
    if ((await this.draft.save()) && created) {
      this.close();
    }
  }

  protected async remove(): Promise<void> {
    const bot = this.draft.bot();
    if (!bot) {
      return;
    }
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t('Delete {name}?', { name: bot.name }),
      message: this.i18n.t(
        'Its folder goes away with its soul and its memory. The conversations stay in the history of its agent.',
      ),
      confirmLabel: 'Delete',
      tone: 'danger',
    });
    if (!confirmed) {
      return;
    }
    try {
      await this.bots.remove(bot.id);
      if (this.selection.botId() === bot.id) {
        this.selection.selectBot('');
      }
      this.close();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected close(): void {
    this.selection.botIdForEditing.set(undefined);
  }

  /** Escape leaves the screen, unless a menu, a dialog or a field used it. */
  protected closeOnEscape(event: Event): void {
    if (!event.defaultPrevented && !this.confirmations.pending()) {
      this.close();
    }
  }
}

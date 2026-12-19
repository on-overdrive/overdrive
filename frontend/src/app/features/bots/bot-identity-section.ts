import { Component, inject, signal } from '@angular/core';
import { Dialogs } from '@wailsio/runtime';
import { ToastStore } from '@core/notifications/toast-store';
import { BotsStore } from '@core/workspace/bots-store';
import { BotAvatar } from '@shared/bot-avatar';
import { BotPortrait } from './bot-portrait';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { BotAppearanceEditor } from './bot-appearance-editor';
import { BotSettingsDraft } from './bot-settings-draft';
import { BotSoul } from './bot-soul';

/** The name, the face and the soul.md of a bot. */
@Component({
  selector: 'app-bot-identity-section',
  imports: [TranslatePipe, BotAvatar, BotPortrait, BotAppearanceEditor, BotSoul, Icon],
  template: `
    <div class="card">
      <div class="who">
        @if (draft.bot(); as bot) {
          <app-bot-portrait [bot]="bot" [size]="72" />
        } @else {
          <app-bot-avatar [avatar]="draft.face()" [name]="draft.name() || 'Bot'" [size]="72" />
        }
        <label class="field">
          <span class="field-label">{{ 'Name' | t }}</span>
          <input
            class="text-input"
            maxlength="40"
            placeholder="Atlas"
            [value]="draft.name()"
            (input)="draft.name.set($any($event.target).value)"
          />
        </label>
        <span class="buttons">
          <button
            type="button"
            class="button"
            [attr.aria-expanded]="customizing()"
            (click)="customizing.set(!customizing())"
          >
            <app-icon name="edit" [size]="14" />{{ 'Customize the face' | t }}
          </button>
          <button
            type="button"
            class="button"
            [disabled]="!draft.bot() || busy()"
            [title]="(draft.bot() ? '' : 'Create the bot first, then give it an image') | t"
            (click)="chooseImage()"
          >
            <app-icon name="push" [size]="14" />{{
              (draft.bot()?.hasImage ? 'Replace the image' : 'Upload an image') | t
            }}
          </button>
          @if (draft.bot()?.hasImage) {
            <button type="button" class="button" [disabled]="busy()" (click)="removeImage()">
              {{ 'Remove the image' | t }}
            </button>
          }
        </span>
      </div>
      @if (draft.bot()?.hasImage) {
        <p class="hint">
          {{
            'The image shows in place of the drawn face, which comes back once the image is removed.'
              | t
          }}
        </p>
      }
      @if (customizing()) {
        <div class="appearance">
          <app-bot-appearance-editor [(face)]="draft.face" [name]="draft.name() || 'Bot'" />
        </div>
      }
    </div>
    @if (draft.bot(); as bot) {
      <app-bot-soul [botId]="bot.id" />
    }
  `,
  styleUrl: './bot-settings-card.css',
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-7);
    }
    .who {
      display: flex;
      flex-wrap: wrap;
      align-items: flex-end;
      gap: var(--space-6);
      padding: var(--space-6);
    }
    .who app-bot-avatar {
      align-self: center;
    }
    .who .field {
      flex: 1 1 200px;
      min-width: 0;
    }
    .buttons {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-3);
    }
    .hint {
      margin: 0;
      padding: 0 var(--space-6) var(--space-5);
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    .appearance {
      padding: var(--space-6);
      border-top: 1px solid var(--color-border);
    }
  `,
})
export class BotIdentitySection {
  protected readonly draft = inject(BotSettingsDraft);
  /** A new bot opens on its face, which the user chooses first. */
  protected readonly customizing = signal(false);
  protected readonly busy = signal(false);
  private readonly bots = inject(BotsStore);
  private readonly toasts = inject(ToastStore);

  /** Asks for a picture, which the backend reads, checks and keeps. */
  protected async chooseImage(): Promise<void> {
    const bot = this.draft.bot();
    if (!bot) {
      return;
    }
    const path = await Dialogs.OpenFile({
      Title: 'Image of the bot',
      CanChooseFiles: true,
      CanChooseDirectories: false,
      ButtonText: 'Choose',
      Filters: [{ DisplayName: 'Images', Pattern: '*.png;*.jpg;*.jpeg;*.webp;*.gif' }],
    });
    if (!path || Array.isArray(path)) {
      return;
    }
    await this.run(() => this.bots.setImage(bot.id, path));
  }

  protected async removeImage(): Promise<void> {
    const bot = this.draft.bot();
    if (bot) {
      await this.run(() => this.bots.removeImage(bot.id));
    }
  }

  private async run(action: () => Promise<void>): Promise<void> {
    this.busy.set(true);
    try {
      await action();
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.busy.set(false);
    }
  }
}

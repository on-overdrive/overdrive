import { Component, inject, signal } from '@angular/core';
import { Dialogs } from '@wailsio/runtime';
import { ToastStore } from '@core/notifications/toast-store';
import { BotsStore } from '@core/workspace/bots-store';
import { BotAvatar } from '@shared/bot-avatar/bot-avatar';
import { BotPortrait } from '../bot-portrait';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { BotAppearanceEditor } from '../bot-appearance-editor/bot-appearance-editor';
import { BotSettingsDraft } from '../bot-settings-draft';
import { BotSoul } from '../bot-soul/bot-soul';

/** The name, the face and the soul.md of a bot. */
@Component({
  selector: 'app-bot-identity-section',
  imports: [TranslatePipe, BotAvatar, BotPortrait, BotAppearanceEditor, BotSoul, Icon],
  templateUrl: './bot-identity-section.html',
  styleUrls: ['../bot-settings-card.css', './bot-identity-section.css'],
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

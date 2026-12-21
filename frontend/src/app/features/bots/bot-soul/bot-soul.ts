import { Component, DestroyRef, effect, inject, input, signal } from '@angular/core';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';
import { BotsStore } from '@core/workspace/bots-store';
import { EditorsStore } from '@core/workspace/editors-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * Shows the soul.md of a bot. Overdrive does not edit it: the bot does, from
 * what the user tells it, and the user in an editor.
 */
@Component({
  selector: 'app-bot-soul',
  imports: [TranslatePipe],
  templateUrl: './bot-soul.html',
  styleUrl: './bot-soul.css',
})
export class BotSoul {
  /** The bot, empty while it is being created. */
  readonly botId = input.required<string>();

  private readonly store = inject(BotsStore);
  private readonly editors = inject(EditorsStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  protected readonly soul = signal('');
  protected readonly editing = signal(false);
  protected readonly saving = signal(false);
  /** The file as written, with the marks of the temperament, and the text being edited. */
  protected readonly source = signal('');
  protected readonly draft = signal('');

  constructor() {
    effect(() => void this.read(this.botId()));
    // The user comes back from the editor.
    const readAgain = (): void => {
      if (!this.editing()) {
        void this.read(this.botId());
      }
    };
    window.addEventListener('focus', readAgain);
    inject(DestroyRef).onDestroy(() => window.removeEventListener('focus', readAgain));
  }

  protected async edit(): Promise<void> {
    try {
      this.source.set(await this.store.soulSource(this.botId()));
      this.draft.set(this.source());
      this.editing.set(true);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async save(): Promise<void> {
    this.saving.set(true);
    try {
      await this.store.setSoul(this.botId(), this.draft());
      this.editing.set(false);
      await this.read(this.botId());
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.saving.set(false);
    }
  }

  private async read(botId: string): Promise<void> {
    if (!botId) {
      return;
    }
    try {
      this.soul.set(await this.store.soul(botId));
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected chooseEditor(event: MouseEvent): void {
    const items: MenuItem[] = this.editors.editors().map((editor) => ({
      label: editor.name,
      icon: 'external',
      run: () => void this.open((path) => this.editors.open(editor.identifier, path)),
    }));
    this.contextMenu.openBelow(event, [
      ...items,
      ...(items.length > 0 ? [{}] : []),
      {
        label: this.i18n.t('The default application'),
        icon: 'file',
        run: () => void this.open((path) => this.editors.reveal(path)),
      },
    ]);
  }

  private async open(launch: (path: string) => Promise<void>): Promise<void> {
    try {
      await launch(await this.store.soulFile(this.botId()));
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

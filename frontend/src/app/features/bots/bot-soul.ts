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
  template: `
    <div class="header">
      <span class="section-title">{{ 'Personality' | t }}</span>
      @if (botId()) {
        <button type="button" class="button small" (click)="chooseEditor($event)">
          {{ 'Open in…' | t }}
        </button>
      }
    </div>
    @if (botId()) {
      <p class="field-hint">
        {{
          'Its soul.md, which it improves from what you tell it. Its temperament writes a part of it; change the rest in your editor.'
            | t
        }}
      </p>
      <pre class="soul" tabindex="0">{{ soul() }}</pre>
    } @else {
      <p class="field-hint">
        {{
          'The temperament you choose for its face also gives it a voice. Then tell it how you want it to be: it keeps that in its soul.md, which you can open in your editor too.'
            | t
        }}
      </p>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-3);
      min-height: 0;
    }
    .header {
      display: flex;
      align-items: center;
      justify-content: space-between;
    }
    .section-title {
      color: var(--color-text-strong);
      font-size: var(--text-base);
      font-weight: 600;
    }
    .field-hint {
      margin: 0;
    }
    .soul {
      flex: 1;
      max-height: 240px;
      margin: 0;
      padding: var(--space-4) var(--space-5);
      overflow: auto;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-background);
      color: var(--color-text);
      font-family: inherit;
      font-size: var(--text-sm);
      line-height: 1.5;
      white-space: pre-wrap;
      overflow-wrap: anywhere;
    }
  `,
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

  constructor() {
    effect(() => void this.read(this.botId()));
    // The user comes back from the editor.
    const readAgain = (): void => void this.read(this.botId());
    window.addEventListener('focus', readAgain);
    inject(DestroyRef).onDestroy(() => window.removeEventListener('focus', readAgain));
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

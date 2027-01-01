import { Component, computed, effect, inject, input, signal } from '@angular/core';
import { Clipboard } from '@wailsio/runtime';
import { ToastStore } from '@core/notifications/toast-store';
import type { ColoredText } from '@shared/code-highlighting';
import { IconButton } from '@shared/icon-button/icon-button';
import { shellModeMessage, ShellCommandRunner } from '../shell-command-runner';

/**
 * A block of code of a message, coloured in its language, with a button that
 * copies it whole and, for a command starting with "!", one that runs it.
 */
@Component({
  selector: 'app-chat-code-block',
  imports: [IconButton],
  templateUrl: './chat-code-block.html',
  styleUrl: './chat-code-block.css',
})
export class ChatCodeBlock {
  readonly text = input.required<string>();
  /** The language the Markdown names, empty when it names none. */
  readonly language = input('');
  private readonly toasts = inject(ToastStore);
  /** Absent outside the chat of an agent with a shell mode. */
  protected readonly runner = inject(ShellCommandRunner, { optional: true });
  protected readonly command = computed(() => shellModeMessage(this.language(), this.text()));
  private readonly colored = signal<{ text: string; parts: ColoredText[] }>({
    text: '',
    parts: [],
  });
  /** While an answer is written, its end stays plain until it is coloured too. */
  protected readonly parts = computed<ColoredText[]>(() => {
    const text = this.text();
    const colored = this.colored();
    if (colored.parts.length === 0 || !text.startsWith(colored.text)) {
      return [{ text, classes: '' }];
    }
    const rest = text.slice(colored.text.length);
    return rest ? [...colored.parts, { text: rest, classes: '' }] : colored.parts;
  });

  constructor() {
    effect(() => void this.loadColors(this.language(), this.text()));
  }

  private async loadColors(language: string, text: string): Promise<void> {
    try {
      const { colorCode } = await import('@shared/code-highlighting');
      const parts = await colorCode(language, text);
      if (this.text() === text && this.language() === language) {
        this.colored.set({ text, parts });
      }
    } catch {
      // The code stays readable without colours.
    }
  }

  protected async copy(): Promise<void> {
    try {
      await Clipboard.SetText(this.text());
      this.toasts.show('Copied', 'success');
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

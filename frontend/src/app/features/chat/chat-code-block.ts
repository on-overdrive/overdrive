import { Component, computed, effect, inject, input, signal } from '@angular/core';
import { Clipboard } from '@wailsio/runtime';
import { ToastStore } from '@core/notifications/toast-store';
import type { ColoredText } from '@shared/code-highlighting';
import { IconButton } from '@shared/icon-button';
import { shellModeMessage, ShellCommandRunner } from './shell-command-runner';

/**
 * A block of code of a message, coloured in its language, with a button that
 * copies it whole and, for a command starting with "!", one that runs it.
 */
@Component({
  selector: 'app-chat-code-block',
  imports: [IconButton],
  template: `
    <pre><code>@for (part of parts(); track $index) {<span [class]="part.classes">{{ part.text }}</span>}</code></pre>
    <div class="actions">
      <app-icon-button
        class="copy"
        icon="copy"
        label="Copy to the clipboard"
        [size]="14"
        (pressed)="copy()"
      />
      @if (runner && command()) {
        <app-icon-button
          class="run"
          icon="play"
          label="Run this command"
          [size]="14"
          [disabled]="!runner.available()"
          (pressed)="runner.run(command())"
        />
      }
    </div>
  `,
  styles: `
    :host {
      position: relative;
      display: block;
      margin: 0 0 var(--space-4);
    }
    pre {
      margin: 0;
      padding: var(--space-4);
      overflow-x: auto;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-window);
      white-space: pre;
    }
    code {
      font-family: var(--font-mono);
      font-size: 0.92em;
    }
    /* Over the code, which a long first line would otherwise show through. */
    .actions {
      position: absolute;
      top: 4px;
      right: 4px;
      display: flex;
    }
    .copy,
    .run {
      display: flex;
      border-radius: var(--radius-sm);
      background: var(--color-window);
    }
    .copy {
      opacity: 0;
    }
    :host(:hover) .copy,
    .copy:focus-within {
      opacity: 1;
    }
  `,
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

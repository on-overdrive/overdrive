import { Component, inject, input } from '@angular/core';
import { Clipboard } from '@wailsio/runtime';
import { ToastStore } from '@core/notifications/toast-store';
import { IconButton } from '@shared/icon-button';

/** A block of code of a message, with a button that copies it whole. */
@Component({
  selector: 'app-chat-code-block',
  imports: [IconButton],
  template: `
    <pre><code>{{ text() }}</code></pre>
    <app-icon-button
      class="copy"
      icon="copy"
      label="Copy to the clipboard"
      [size]="14"
      (pressed)="copy()"
    />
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
    .copy {
      position: absolute;
      top: 4px;
      right: 4px;
      display: flex;
      border-radius: var(--radius-sm);
      background: var(--color-window);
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
  private readonly toasts = inject(ToastStore);

  protected async copy(): Promise<void> {
    try {
      await Clipboard.SetText(this.text());
      this.toasts.show('Copied', 'success');
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

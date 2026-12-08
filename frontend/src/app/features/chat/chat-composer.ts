import { Component, ElementRef, inject, input, output, signal, viewChild } from '@angular/core';
import { Dialogs } from '@wailsio/runtime';
import { ToastStore } from '@core/notifications/toast-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ChatModelChip } from './chat-model-chip';
import { fileMention } from './file-mention';

/**
 * The card the user writes to the agent in: the text, then a toolbar to
 * mention files, see or switch the model, and send or stop. Enter sends,
 * Shift+Enter breaks the line.
 */
@Component({
  selector: 'app-chat-composer',
  imports: [Icon, TranslatePipe, ChatModelChip],
  template: `
    <div class="card" [class.disabled]="disabled()" (click)="field.focus()">
      <textarea
        #field
        rows="2"
        [attr.aria-label]="'Message the agent' | t"
        [placeholder]="placeholder() | t"
        [value]="text()"
        [disabled]="disabled()"
        (input)="change()"
        (keydown)="keydown($event)"
      ></textarea>
      <div class="toolbar" (click)="$event.stopPropagation()">
        <button
          type="button"
          class="tool"
          [disabled]="disabled()"
          [attr.title]="'Mention files' | t"
          [attr.aria-label]="'Mention files' | t"
          (click)="mentionFiles()"
        >
          <app-icon name="plus" [size]="16" />
        </button>
        <app-chat-model-chip
          [taskId]="taskId()"
          [terminalId]="terminalId()"
          [provider]="provider()"
          [agentName]="agentName()"
          [running]="!disabled()"
          (command)="sent.emit($event)"
        />
        <span class="spacer"></span>
        @if (working()) {
          <button
            type="button"
            class="tool"
            [attr.title]="'Stop the turn' | t"
            [attr.aria-label]="'Stop the turn' | t"
            (click)="stopped.emit()"
          >
            <app-icon name="stop" [size]="16" />
          </button>
        }
        <button
          type="button"
          class="send"
          [disabled]="disabled() || text().trim() === ''"
          [attr.title]="'Send' | t"
          [attr.aria-label]="'Send' | t"
          (click)="send()"
        >
          <app-icon name="push" [size]="15" />
        </button>
      </div>
    </div>
  `,
  styles: `
    :host {
      display: block;
      padding: 0 max(var(--space-6), calc((100% - 760px) / 2)) var(--space-6);
    }
    .card {
      display: flex;
      flex-direction: column;
      gap: var(--space-2);
      padding: var(--space-5) var(--space-4) var(--space-3);
      border: 1px solid var(--color-border);
      border-radius: 14px;
      background: var(--color-surface);
      cursor: text;
      transition: border-color 120ms ease;
    }
    .card:focus-within {
      border-color: var(--color-border-strong);
    }
    .card.disabled {
      opacity: 0.7;
    }
    textarea {
      min-height: 44px;
      max-height: 240px;
      padding: 0 var(--space-3);
      border: none;
      outline: none;
      background: none;
      color: var(--color-text-strong);
      font: inherit;
      font-size: var(--text-md);
      line-height: 1.5;
      resize: none;
    }
    textarea::placeholder {
      color: var(--color-text-subtle);
    }
    .toolbar {
      display: flex;
      align-items: center;
      gap: var(--space-2);
      cursor: default;
    }
    .spacer {
      flex: 1;
    }
    .tool {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 28px;
      height: 28px;
      padding: 0;
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text-muted);
      cursor: pointer;
    }
    .tool:hover:not(:disabled) {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    .send {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 30px;
      height: 30px;
      padding: 0;
      border: none;
      border-radius: 50%;
      background: var(--color-accent);
      color: var(--color-on-accent);
      cursor: pointer;
    }
    .send:disabled {
      background: var(--color-hover);
      color: var(--color-text-subtle);
      cursor: default;
    }
  `,
})
export class ChatComposer {
  readonly taskId = input.required<string>();
  readonly terminalId = input.required<string>();
  readonly provider = input('');
  readonly agentName = input('');
  /** The folder file mentions are relative to. */
  readonly worktreePath = input('');
  readonly working = input(false);
  readonly disabled = input(false);
  readonly placeholder = input('Message the agent, tag @files, or use /commands');
  readonly sent = output<string>();
  readonly stopped = output();

  private readonly toasts = inject(ToastStore);
  protected readonly field = viewChild.required<ElementRef<HTMLTextAreaElement>>('field');
  protected readonly text = signal('');

  protected change(): void {
    this.text.set(this.field().nativeElement.value);
    this.fitHeight();
  }

  protected keydown(event: KeyboardEvent): void {
    if (event.key === 'Enter' && !event.shiftKey && !event.isComposing) {
      event.preventDefault();
      this.send();
    }
  }

  protected send(): void {
    const text = this.text().trim();
    if (text === '' || this.disabled()) {
      return;
    }
    this.sent.emit(text);
    this.text.set('');
    this.field().nativeElement.value = '';
    this.fitHeight();
  }

  /** Inserts an @ mention of each chosen file where the cursor is. */
  protected async mentionFiles(): Promise<void> {
    try {
      const chosen = await Dialogs.OpenFile({
        Title: 'Mention files',
        CanChooseFiles: true,
        CanChooseDirectories: true,
        AllowsMultipleSelection: true,
        Directory: this.worktreePath() || undefined,
        ButtonText: 'Mention',
      });
      const paths = (Array.isArray(chosen) ? chosen : [chosen]).filter(Boolean);
      if (paths.length === 0) {
        return;
      }
      const mentions = paths.map((path) => fileMention(path, this.worktreePath())).join(' ');
      const field = this.field().nativeElement;
      const start = field.selectionStart ?? field.value.length;
      const before = field.value.slice(0, start);
      const after = field.value.slice(field.selectionEnd ?? start);
      const spacer = before === '' || /\s$/.test(before) ? '' : ' ';
      field.value = `${before}${spacer}${mentions} ${after}`;
      this.text.set(field.value);
      field.focus();
      this.fitHeight();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** The field grows with its text, up to its maximum height. */
  private fitHeight(): void {
    const field = this.field().nativeElement;
    field.style.height = 'auto';
    field.style.height = `${field.scrollHeight}px`;
  }
}

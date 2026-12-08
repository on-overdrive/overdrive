import { Component, ElementRef, inject, input, output, signal, viewChild } from '@angular/core';
import { Service as ConversationsService, type Command } from '@backend/features/conversations';
import { Dialogs } from '@wailsio/runtime';
import { ToastStore } from '@core/notifications/toast-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ChatModelChip } from './chat-model-chip';
import { ChatSuggestions, type Suggestion } from './chat-suggestions';
import {
  baseName,
  findTrigger,
  folderOf,
  rankCommands,
  rankFiles,
  type CompletionTrigger,
} from './completion';
import { fileMention } from './file-mention';

/** How long the files of the worktree are reused for @ completion. */
const FILES_LIFETIME_MILLISECONDS = 20_000;

/**
 * The card the user writes to the agent in: the text, then a toolbar to
 * mention files, see or switch the model, and send or stop. Enter sends,
 * Shift+Enter breaks the line.
 */
@Component({
  selector: 'app-chat-composer',
  imports: [Icon, TranslatePipe, ChatModelChip, ChatSuggestions],
  template: `
    @if (trigger(); as trigger) {
      <app-chat-suggestions
        class="suggestions"
        [title]="trigger.kind === 'command' ? 'Commands' : 'Files'"
        [suggestions]="suggestions()"
        [active]="active()"
        [loading]="loading()"
        (hovered)="active.set($event)"
        (chosen)="choose($event)"
      />
    }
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
        (click)="complete()"
        (blur)="closeSuggestions()"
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
      position: relative;
      display: block;
      padding: 0 max(var(--space-6), calc((100% - 760px) / 2)) var(--space-6);
    }
    .suggestions {
      position: absolute;
      right: max(var(--space-6), calc((100% - 760px) / 2));
      bottom: calc(100% - var(--space-2));
      left: max(var(--space-6), calc((100% - 760px) / 2));
      z-index: 5;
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

  /** The / or @ being completed, if any. */
  protected readonly trigger = signal<CompletionTrigger | undefined>(undefined);
  protected readonly suggestions = signal<Suggestion[]>([]);
  protected readonly active = signal(0);
  protected readonly loading = signal(false);
  /** The commands and files read, with the task and agent they are of. */
  private commands: { of: string; list: Command[] } | undefined;
  private files: { of: string; list: string[]; readAt: number } | undefined;

  protected change(): void {
    this.text.set(this.field().nativeElement.value);
    this.fitHeight();
    this.complete();
  }

  protected keydown(event: KeyboardEvent): void {
    if (event.isComposing) {
      return;
    }
    if (this.trigger()) {
      const count = this.suggestions().length;
      switch (event.key) {
        case 'ArrowDown':
        case 'ArrowUp':
          event.preventDefault();
          if (count > 0) {
            const step = event.key === 'ArrowDown' ? 1 : -1;
            this.active.set((this.active() + step + count) % count);
          }
          return;
        case 'Enter':
        case 'Tab':
          if (count > 0 && !event.shiftKey) {
            event.preventDefault();
            this.choose(this.suggestions()[this.active()]);
            return;
          }
          break;
        case 'Escape':
          event.preventDefault();
          event.stopPropagation();
          this.closeSuggestions();
          return;
      }
    }
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      this.send();
    } else if (
      event.key === 'ArrowLeft' ||
      event.key === 'ArrowRight' ||
      event.key === 'Home' ||
      event.key === 'End'
    ) {
      // The cursor moves after the key: complete where it lands.
      setTimeout(() => this.complete());
    }
  }

  /** Opens, updates or closes the completions for the text before the cursor. */
  protected complete(): void {
    const field = this.field().nativeElement;
    const trigger =
      field.selectionStart === field.selectionEnd
        ? findTrigger(field.value, field.selectionStart ?? field.value.length)
        : undefined;
    const previous = this.trigger();
    this.trigger.set(trigger);
    if (!trigger) {
      this.suggestions.set([]);
      return;
    }
    if (previous?.kind !== trigger.kind || previous.query !== trigger.query) {
      this.active.set(0);
    }
    this.suggestions.set(this.suggestionsFor(trigger));
    void this.load(trigger.kind);
  }

  protected closeSuggestions(): void {
    this.trigger.set(undefined);
    this.suggestions.set([]);
  }

  /** Puts a choice in place of the / or @ and what was typed after it. */
  protected choose(suggestion: Suggestion | undefined): void {
    const trigger = this.trigger();
    if (!suggestion || !trigger) {
      return;
    }
    const field = this.field().nativeElement;
    const cursor = field.selectionStart ?? field.value.length;
    const after = field.value.slice(cursor);
    const insert =
      suggestion.continues || after.startsWith(' ') ? suggestion.insert : suggestion.insert + ' ';
    field.value = field.value.slice(0, trigger.start) + insert + after;
    const position = trigger.start + insert.length;
    field.setSelectionRange(position, position);
    field.focus();
    this.text.set(field.value);
    this.fitHeight();
    if (suggestion.continues) {
      this.complete();
    } else {
      this.closeSuggestions();
    }
  }

  private suggestionsFor(trigger: CompletionTrigger): Suggestion[] {
    if (trigger.kind === 'command') {
      return rankCommands(
        this.commands?.of === `${this.taskId()}:${this.provider()}` ? this.commands.list : [],
        trigger.query,
        50,
      ).map((command) => ({
        key: command.name,
        icon: command.source === 'skill' ? 'sparkle' : 'terminal',
        label: '/' + command.name,
        detail: command.argument,
        hint: command.description,
        insert: '/' + command.name,
        continues: false,
      }));
    }
    return rankFiles(
      this.files?.of === this.taskId() ? this.files.list : [],
      trigger.query,
      50,
    ).map((path) => {
      const folder = path.endsWith('/');
      const mention = fileMention(path, '');
      return {
        key: path,
        icon: folder ? 'folder' : 'file',
        label: baseName(path),
        detail: folderOf(path),
        hint: '',
        insert: mention,
        // Inside a folder, the completion goes on with its files.
        continues: folder && !mention.startsWith('@"'),
      };
    });
  }

  /** Reads the commands once, and the files again when they may have changed. */
  private async load(kind: CompletionTrigger['kind']): Promise<void> {
    const commandsOf = `${this.taskId()}:${this.provider()}`;
    const stale =
      kind === 'command'
        ? this.commands?.of !== commandsOf
        : this.files?.of !== this.taskId() ||
          Date.now() - this.files.readAt > FILES_LIFETIME_MILLISECONDS;
    if (!stale || this.loading()) {
      return;
    }
    this.loading.set(true);
    try {
      if (kind === 'command') {
        const list = (await ConversationsService.Commands(this.taskId(), this.provider())) ?? [];
        this.commands = { of: commandsOf, list };
      } else {
        const taskId = this.taskId();
        const list = (await ConversationsService.Files(taskId)) ?? [];
        this.files = { of: taskId, list, readAt: Date.now() };
      }
    } catch (error) {
      this.toasts.showFailure(error);
      // A failure is not retried at every key, only once the list would be stale.
      if (kind === 'command') {
        this.commands = { of: commandsOf, list: [] };
      } else {
        this.files = { of: this.taskId(), list: [], readAt: Date.now() };
      }
    } finally {
      this.loading.set(false);
    }
    const trigger = this.trigger();
    if (trigger?.kind === kind) {
      this.suggestions.set(this.suggestionsFor(trigger));
    }
  }

  protected send(): void {
    const text = this.text().trim();
    if (text === '' || this.disabled()) {
      return;
    }
    this.sent.emit(text);
    this.closeSuggestions();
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

import {
  afterNextRender,
  Component,
  computed,
  DestroyRef,
  effect,
  ElementRef,
  inject,
  Injector,
  input,
  output,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { onWindows } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import type { TerminalFilesDroppedEvent } from '@backend/domain';
import { Dialogs } from '@wailsio/runtime';
import { ToastStore } from '@core/notifications/toast-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { attachedPath } from './attached-path';
import { ChatAttachments } from './chat-attachments';
import { ChatDictationButton } from './chat-dictation-button';
import { ChatModeChip } from './chat-mode-chip';
import { ChatModelChip } from './chat-model-chip';
import { ImagePreview } from './image-preview';
import { ChatSuggestions, type Suggestion } from './chat-suggestions';
import { findTrigger, opensInTerminal } from './completion';
import { ComposerCompletion } from './composer-completion';
import { fileMention } from './file-mention';
import { ChatDraftStore } from './chat-draft-store';
import { PastedAttachments } from './pasted-attachments';
import { SendNowShortcut } from './send-now-shortcut';

/** The agent that runs a message starting with "!" as a shell command. */
const SHELL_MODE_PROVIDER = 'claude-code';

/**
 * The card the user writes to the agent in: the text, then a toolbar to
 * mention files, see or switch the model and the mode, and send or stop. Enter sends,
 * Shift+Enter breaks the line, and Control+X then S sends without waiting for
 * the agent to end its turn.
 */
@Component({
  selector: 'app-chat-composer',
  imports: [
    Icon,
    TranslatePipe,
    ChatAttachments,
    ChatDictationButton,
    ChatModeChip,
    ChatModelChip,
    ChatSuggestions,
    ImagePreview,
  ],
  templateUrl: './chat-composer.html',
  styleUrl: './chat-composer.css',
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
  /** Whether the agent runs, to take commands such as a change of model. */
  readonly running = input(true);
  /** Keeps the message in the field for now, while it can still be written. */
  readonly held = input(false);
  readonly placeholder = input('Message the agent, tag @files, or use /commands');
  /** Whether the agent works and can take a message before its turn ends. */
  readonly hurriable = input(false);
  /** Whether messages wait in the agent's queue, that the up arrow takes back. */
  readonly queueEditable = input(false);
  /** The up arrow in an empty field asks for the queued messages, to edit them. */
  readonly queueEdited = output();
  /** The next message the agent suggests, which Tab writes in the empty field. */
  readonly promptSuggestion = input('');
  readonly sent = output<string>();
  /** A message to take now, with those that wait; empty for those alone. */
  readonly sentNow = output<string>();
  /** A command was sent that shows its screen in the terminal, not in the chat. */
  readonly terminalNeeded = output();
  readonly stopped = output();

  private readonly toasts = inject(ToastStore);
  private readonly drafts = inject(ChatDraftStore);
  private readonly injector = inject(Injector);
  private readonly sendNowShortcut = new SendNowShortcut();
  /** The agent the message being written is for. */
  private draftKey = '';
  protected readonly field = viewChild.required<ElementRef<HTMLTextAreaElement>>('field');
  private readonly dictation = viewChild(ChatDictationButton);
  protected readonly text = signal('');
  /** Whether the message will run as a shell command, as it starts with "!". */
  protected readonly shellMode = computed(
    () => this.provider() === SHELL_MODE_PROVIDER && this.text().startsWith('!'),
  );
  /** The images pasted for the next message. */
  protected readonly attachments = new PastedAttachments(
    (preview, path) => this.drafts.settle(preview, path),
    (error) => this.toasts.showFailure(error),
  );
  /** The image shown whole, if any. */
  protected readonly previewed = signal('');
  protected readonly completion = new ComposerCompletion(
    { taskId: this.taskId, terminalId: this.terminalId, provider: this.provider },
    (error) => this.toasts.showFailure(error),
  );
  /** The argument of the command just completed, shown faint until something is typed after it. */
  protected readonly argumentHint = computed(() => {
    const completed = /^\/(\S+) $/.exec(this.text());
    const name = completed?.[1];
    return name
      ? (this.completion.knownCommands().find((command) => command.name === name)?.argument ?? '')
      : '';
  });
  /** Whether there is something to send, its images saved. */
  protected readonly canSend = computed(
    () =>
      !this.disabled() &&
      !this.held() &&
      (this.text().trim() !== '' || this.attachments.list().length > 0) &&
      this.attachments.allSaved(),
  );

  constructor() {
    // The message being written stays with its agent when another one shows.
    effect(() => {
      const key = `${this.taskId()}/${this.terminalId()}`;
      untracked(() => this.switchDraft(key));
    });
    const stopListening = onRuntimeEvent<TerminalFilesDroppedEvent>(
      'chat:files-dropped',
      (event) => {
        if (event.terminalId === this.terminalId() && !this.disabled()) {
          this.mentionPaths(event.paths ?? []);
        }
      },
    );
    inject(DestroyRef).onDestroy(() => {
      stopListening();
      this.keepDraft();
    });
  }

  private switchDraft(key: string): void {
    if (key === this.draftKey) {
      return;
    }
    this.keepDraft();
    this.draftKey = key;
    const draft = this.drafts.take(key);
    this.completion.close();
    this.text.set(draft?.text ?? '');
    this.attachments.list.set(draft?.attachments ?? []);
    afterNextRender(() => this.fitHeight(), { injector: this.injector });
  }

  private keepDraft(): void {
    if (this.draftKey) {
      this.drafts.keep(this.draftKey, { text: this.text(), attachments: this.attachments.list() });
    }
  }

  protected change(): void {
    this.text.set(this.field().nativeElement.value);
    this.fitHeight();
    this.complete();
  }

  protected keydown(event: KeyboardEvent): void {
    if (event.isComposing) {
      return;
    }
    const dictation = this.dictation();
    if (event.key === 'Escape' && dictation?.recording()) {
      event.preventDefault();
      event.stopPropagation();
      void dictation.cancel();
      return;
    }
    const field = this.field().nativeElement;
    const step = this.sendNowShortcut.press(event, field.selectionStart !== field.selectionEnd);
    if (step !== 'none') {
      event.preventDefault();
      event.stopPropagation();
      if (step === 'completed') {
        this.sendNow();
      }
      return;
    }
    if (this.completion.trigger() && this.completeWithKey(event)) {
      return;
    }
    if (event.key === 'Tab' && !event.shiftKey && this.promptSuggestion() && field.value === '') {
      event.preventDefault();
      this.takeSuggestion();
      return;
    }
    if (
      event.key === 'ArrowUp' &&
      this.queueEditable() &&
      field.value.trim() === '' &&
      !event.shiftKey &&
      !event.altKey &&
      !event.metaKey &&
      !event.ctrlKey
    ) {
      event.preventDefault();
      this.queueEdited.emit();
      return;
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

  /** Moves in or takes the open completions; returns whether the key served. */
  private completeWithKey(event: KeyboardEvent): boolean {
    switch (event.key) {
      case 'ArrowDown':
      case 'ArrowUp':
        event.preventDefault();
        this.completion.move(event.key === 'ArrowDown' ? 1 : -1);
        return true;
      case 'Enter':
      case 'Tab':
        if (this.completion.suggestions().length > 0 && !event.shiftKey) {
          event.preventDefault();
          this.choose(this.completion.chosen());
          return true;
        }
        return false;
      case 'Escape':
        event.preventDefault();
        event.stopPropagation();
        this.completion.close();
        return true;
    }
    return false;
  }

  /** Writes the suggested message in the field, to change or send. */
  protected takeSuggestion(): void {
    this.restore(this.promptSuggestion());
  }

  /** Opens, updates or closes the completions for the text before the cursor. */
  protected complete(): void {
    const field = this.field().nativeElement;
    this.completion.show(
      field.selectionStart === field.selectionEnd
        ? findTrigger(field.value, field.selectionStart ?? field.value.length)
        : undefined,
    );
  }

  /** Puts a choice in place of the / or @ and what was typed after it. */
  protected choose(suggestion: Suggestion | undefined): void {
    const trigger = this.completion.trigger();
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
      this.completion.close();
    }
  }

  /** Sends without waiting for the turn to end, or as usual when none runs. */
  private sendNow(): void {
    const empty = this.text().trim() === '' && this.attachments.list().length === 0;
    if (!this.hurriable()) {
      this.send();
    } else if (!empty) {
      this.send(true);
    } else if (!this.disabled() && !this.held()) {
      this.sentNow.emit('');
    }
  }

  protected send(now = false): void {
    if (!this.canSend()) {
      return;
    }
    // The images follow the text as paths, which the agent attaches.
    const paths = this.attachments
      .list()
      .map((attachment) => attachedPath(attachment.path, onWindows()));
    const message = [this.text().trim(), ...paths].filter(Boolean).join(' ');
    (now ? this.sentNow : this.sent).emit(message);
    if (opensInTerminal(message, this.completion.knownCommands())) {
      this.terminalNeeded.emit();
    }
    this.attachments.clear();
    this.completion.close();
    this.text.set('');
    this.field().nativeElement.value = '';
    this.fitHeight();
  }

  /**
   * The field takes text only: an image of the clipboard, such as a
   * screenshot, becomes an attachment, shown at once and saved to a file
   * the agent attaches when the message is sent.
   */
  protected pasteImage(event: ClipboardEvent): void {
    if (this.attachments.paste(event.clipboardData)) {
      event.preventDefault();
    }
  }

  /** Puts text where the cursor is, with a space on each side. */
  protected insertAtCursor(inserted: string): void {
    const field = this.field().nativeElement;
    const start = field.selectionStart ?? field.value.length;
    const before = field.value.slice(0, start);
    const after = field.value.slice(field.selectionEnd ?? start);
    const spacer = before === '' || /\s$/.test(before) ? '' : ' ';
    field.value = `${before}${spacer}${inserted} ${after}`;
    const position = before.length + spacer.length + inserted.length + 1;
    field.setSelectionRange(position, position);
    this.text.set(field.value);
    field.focus();
    this.fitHeight();
  }

  /** Takes the keyboard, unless there is no one to write to. */
  focus(): void {
    this.field().nativeElement.focus();
  }

  /** Puts a message that could not be sent back in the field, before what was written since. */
  restore(message: string): void {
    const field = this.field().nativeElement;
    field.value = field.value.trim() === '' ? message : `${message}\n${field.value}`;
    this.text.set(field.value);
    this.fitHeight();
    field.focus();
  }

  /** Inserts an @ mention of each file or folder where the cursor is. */
  private mentionPaths(paths: readonly string[]): void {
    const mentioned = paths.filter(Boolean);
    if (mentioned.length > 0) {
      this.insertAtCursor(
        mentioned.map((path) => fileMention(path, this.worktreePath())).join(' '),
      );
    }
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
      this.mentionPaths(Array.isArray(chosen) ? chosen : [chosen]);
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

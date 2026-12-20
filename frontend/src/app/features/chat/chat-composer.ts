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
import { Service as ConversationsService, type Command } from '@backend/features/conversations';
import { Service as TerminalsService } from '@backend/features/terminals';
import { encodeBase64 } from '@core/runtime/base64';
import { inDesktopHost, onWindows } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import type { TerminalFilesDroppedEvent } from '@backend/domain';
import { Dialogs } from '@wailsio/runtime';
import { DictationStore } from '@core/dictation/dictation-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ToastStore } from '@core/notifications/toast-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { attachedPath } from './attached-path';
import { ChatModeChip } from './chat-mode-chip';
import { ChatModelChip } from './chat-model-chip';
import { ImagePreview } from './image-preview';
import { VoiceRecorder } from './voice-recorder';
import { ChatSuggestions, type Suggestion } from './chat-suggestions';
import {
  baseName,
  findTrigger,
  folderOf,
  opensInTerminal,
  outsideQuery,
  rankCommands,
  rankEntries,
  rankFiles,
  type CompletionTrigger,
} from './completion';
import { fileMention } from './file-mention';
import { ChatDraftStore } from './chat-draft-store';
import { SendNowShortcut } from './send-now-shortcut';

/** An image pasted for the next message: its preview, then its saved file. */
interface Attachment {
  preview: string;
  /** Empty while the image is being saved. */
  path: string;
}

/** A dictation stops by itself after this long, as Whisper reads it whole. */
const MAXIMUM_DICTATION_SECONDS = 300;

/** How long the commands, and the files of the worktree, are reused for completion. */
const COMPLETIONS_LIFETIME_MILLISECONDS = 20_000;

/** How many completions show at most: files, and commands while only / is typed. */
const SUGGESTION_LIMIT = 50;

/** How many command completions show at most once a letter follows the /. */
const COMMAND_SUGGESTION_LIMIT = 5;

/** The agent that runs a message starting with "!" as a shell command. */
const SHELL_MODE_PROVIDER = 'claude-code';

/** The suggestion that goes up to the folder above. */
const PARENT_FOLDER = '../';

/**
 * The card the user writes to the agent in: the text, then a toolbar to
 * mention files, see or switch the model and the mode, and send or stop. Enter sends,
 * Shift+Enter breaks the line, and Control+X then S sends without waiting for
 * the agent to end its turn.
 */
@Component({
  selector: 'app-chat-composer',
  imports: [Icon, TranslatePipe, ChatModeChip, ChatModelChip, ChatSuggestions, ImagePreview],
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
    @if (previewed(); as previewed) {
      <app-image-preview [source]="previewed" (closed)="this.previewed.set('')" />
    }
    <!-- Files dropped here come back from the backend with their paths. -->
    <div
      class="card"
      data-file-drop-target
      [attr.data-chat-terminal-id]="terminalId()"
      [class.disabled]="disabled()"
      [class.shell]="shellMode()"
      (click)="field.focus()"
    >
      @if (attachments().length > 0) {
        <div class="attachments" (click)="$event.stopPropagation()">
          @for (attachment of attachments(); track attachment.preview) {
            <div class="attachment" [class.saving]="!attachment.path">
              <button
                type="button"
                class="thumbnail"
                [attr.aria-label]="'Show the image' | t"
                (click)="previewed.set(attachment.preview)"
              >
                <img [src]="attachment.preview" alt="" />
              </button>
              <button
                type="button"
                class="remove"
                [attr.title]="'Remove the image' | t"
                [attr.aria-label]="'Remove the image' | t"
                (click)="removeAttachment(attachment)"
              >
                <app-icon name="close" [size]="10" />
              </button>
            </div>
          }
        </div>
      }
      <div class="field">
        @if (argumentHint(); as argumentHint) {
          <div class="argument-hint" aria-hidden="true">
            <span class="typed">{{ text() }}</span>{{ argumentHint }}
          </div>
        }
        <textarea
          #field
          rows="2"
          [attr.aria-label]="'Message the agent' | t"
          [placeholder]="promptSuggestion() || (placeholder() | t)"
          [value]="text()"
          [class.suggested]="promptSuggestion()"
          [disabled]="disabled()"
          (input)="change()"
          (keydown)="keydown($event)"
          (click)="complete()"
          (paste)="pasteImage($event)"
          (blur)="closeSuggestions()"
        ></textarea>
        @if (promptSuggestion() && text() === '' && !disabled()) {
          <button
            type="button"
            class="take-suggestion"
            [attr.title]="'Use the suggestion' | t"
            [attr.aria-label]="'Use the suggestion' | t"
            (click)="takeSuggestion()"
          >
            <kbd>Tab</kbd>
          </button>
        }
      </div>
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
          [running]="running()"
          (command)="sent.emit($event)"
        />
        <app-chat-mode-chip
          [taskId]="taskId()"
          [terminalId]="terminalId()"
          [provider]="provider()"
          [running]="running()"
          [working]="working()"
        />
        @if (shellMode()) {
          <span class="shell-badge">{{ 'Shell mode' | t }}</span>
        }
        <span class="spacer"></span>
        <ng-content select="[chatComposerTool]" />
        @if (dictationEnabled() || dictation() !== 'idle') {
          @if (dictation() === 'recording') {
            <span class="recording">
              <span class="level" [style.transform]="'scale(' + (0.6 + level() * 0.8) + ')'"></span>
              {{ elapsed() }}
            </span>
          }
          <button
            type="button"
            class="tool"
            [class.listening]="dictation() === 'recording'"
            [disabled]="disabled() || dictation() === 'transcribing'"
            [attr.title]="dictationLabel() | t"
            [attr.aria-label]="dictationLabel() | t"
            [attr.aria-pressed]="dictation() === 'recording'"
            (click)="toggleDictation()"
          >
            @if (dictation() === 'transcribing') {
              <span class="spinner"></span>
            } @else {
              <app-icon [name]="dictation() === 'recording' ? 'stop' : 'microphone'" [size]="16" />
            }
          </button>
        }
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
          [disabled]="!canSend()"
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
    .card.file-drop-target-active {
      border-color: var(--color-accent);
      border-style: dashed;
      background: color-mix(in srgb, var(--color-accent) 6%, var(--color-surface));
    }
    .card.disabled {
      opacity: 0.7;
    }
    .card.shell {
      border-color: var(--color-warning);
    }
    .card.shell textarea {
      font-family: var(--font-mono);
    }
    .shell-badge {
      padding: 2px var(--space-3);
      border-radius: var(--radius-md);
      background: color-mix(in srgb, var(--color-warning) 14%, transparent);
      color: var(--color-warning);
      font-size: var(--text-sm);
    }
    .attachments {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-3);
      padding: 0 var(--space-3) var(--space-2);
      cursor: default;
    }
    .attachment {
      position: relative;
    }
    .attachment.saving {
      opacity: 0.55;
    }
    .thumbnail {
      display: block;
      width: 64px;
      height: 64px;
      padding: 0;
      overflow: hidden;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-background);
      cursor: zoom-in;
    }
    .thumbnail img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
    .remove {
      position: absolute;
      top: -6px;
      right: -6px;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 18px;
      height: 18px;
      padding: 0;
      border: 1px solid var(--color-border);
      border-radius: 50%;
      background: var(--color-surface);
      color: var(--color-text-muted);
      opacity: 0;
      cursor: pointer;
      transition: opacity 120ms ease;
    }
    .attachment:hover .remove,
    .remove:focus-visible {
      opacity: 1;
    }
    .remove:hover {
      color: var(--color-text-strong);
    }
    .field {
      position: relative;
      display: flex;
      flex-direction: column;
    }
    .argument-hint {
      position: absolute;
      inset: 0;
      padding: 0 var(--space-3);
      overflow: hidden;
      color: var(--color-text-subtle);
      font-size: var(--text-md);
      line-height: 1.5;
      white-space: pre-wrap;
      pointer-events: none;
    }
    .argument-hint .typed {
      visibility: hidden;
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
    /* Leaves room for the key that takes the suggestion. */
    textarea.suggested:placeholder-shown {
      padding-right: 48px;
    }
    .take-suggestion {
      position: absolute;
      top: 0;
      right: 0;
      padding: 0;
      border: none;
      background: none;
      cursor: pointer;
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
    .recording {
      display: inline-flex;
      align-items: center;
      gap: var(--space-3);
      color: var(--color-danger);
      font-size: var(--text-sm);
      font-variant-numeric: tabular-nums;
    }
    .level {
      width: 8px;
      height: 8px;
      border-radius: 50%;
      background: var(--color-danger);
      transition: transform 80ms linear;
    }
    .tool.listening {
      background: color-mix(in srgb, var(--color-danger) 16%, transparent);
      color: var(--color-danger);
    }
    .spinner {
      width: 14px;
      height: 14px;
      border: 2px solid var(--color-border-strong);
      border-top-color: var(--color-text-strong);
      border-radius: 50%;
      animation: spin 0.8s linear infinite;
    }
    @keyframes spin {
      to {
        transform: rotate(360deg);
      }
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
  protected readonly text = signal('');
  /** Whether the message will run as a shell command, as it starts with "!". */
  protected readonly shellMode = computed(
    () => this.provider() === SHELL_MODE_PROVIDER && this.text().startsWith('!'),
  );
  /** The images pasted for the next message. */
  protected readonly attachments = signal<Attachment[]>([]);
  /** The image shown whole, if any. */
  protected readonly previewed = signal('');
  private readonly dictationStore = inject(DictationStore);
  /** Whether the settings offer dictation; a dictation under way still ends. */
  protected readonly dictationEnabled = this.dictationStore.enabled;
  private readonly panels = inject(PanelsStore);
  private readonly recorder = new VoiceRecorder();
  protected readonly dictation = signal<'idle' | 'recording' | 'transcribing'>('idle');
  /** How loud the microphone is, from 0 to 1. */
  protected readonly level = signal(0);
  private readonly recordingSeconds = signal(0);
  private recordingTimer: ReturnType<typeof setInterval> | undefined;
  protected readonly elapsed = computed(() => {
    const seconds = this.recordingSeconds();
    return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
  });
  protected readonly dictationLabel = computed(() =>
    this.dictation() === 'recording'
      ? 'Stop and transcribe'
      : this.dictation() === 'transcribing'
        ? 'Transcribing…'
        : 'Dictate',
  );

  /** The / or @ being completed, if any. */
  protected readonly trigger = signal<CompletionTrigger | undefined>(undefined);
  protected readonly suggestions = signal<Suggestion[]>([]);
  protected readonly active = signal(0);
  protected readonly loading = signal(false);
  /** The commands and files read, with the agent or task they are of. */
  private commands: { of: string; list: Command[]; readAt: number } | undefined;
  /** The argument of the command just completed, shown faint until something is typed after it. */
  protected readonly argumentHint = computed(() => {
    const completed = /^\/(\S+) $/.exec(this.text());
    const name = completed?.[1];
    return name
      ? (this.knownCommands().find((command) => command.name === name)?.argument ?? '')
      : '';
  });
  private files: { of: string; list: string[]; readAt: number } | undefined;
  /** The entries of the folders outside the worktree, by task and folder. */
  private readonly folders = new Map<string, { list: string[]; readAt: number }>();

  constructor() {
    if (this.dictationStore.enabled()) {
      void this.dictationStore.refresh();
    }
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
      clearInterval(this.recordingTimer);
      void this.recorder.cancel();
    });
  }

  private switchDraft(key: string): void {
    if (key === this.draftKey) {
      return;
    }
    this.keepDraft();
    this.draftKey = key;
    const draft = this.drafts.take(key);
    this.closeSuggestions();
    this.text.set(draft?.text ?? '');
    this.attachments.set(draft?.attachments ?? []);
    afterNextRender(() => this.fitHeight(), { injector: this.injector });
  }

  private keepDraft(): void {
    if (this.draftKey) {
      this.drafts.keep(this.draftKey, { text: this.text(), attachments: this.attachments() });
    }
  }

  /** Starts listening, or stops and puts what was said where the cursor is. */
  protected async toggleDictation(): Promise<void> {
    if (this.dictation() === 'recording') {
      await this.finishDictation();
      return;
    }
    if (this.dictation() !== 'idle') {
      return;
    }
    if (!this.dictationStore.ready()) {
      await this.dictationStore.refresh().catch(() => undefined);
      if (!this.dictationStore.ready()) {
        this.toasts.show(
          this.dictationStore.missing() === 'program'
            ? 'Voice dictation needs whisper.cpp. Install it in Settings → General.'
            : 'Voice dictation needs a model. Download one in Settings → General.',
          'information',
          { label: 'Open the settings', run: () => this.panels.openSettings('general') },
        );
        return;
      }
    }
    try {
      await this.recorder.start((level) => this.level.set(level));
    } catch (error) {
      if (error instanceof DOMException && error.name === 'NotAllowedError') {
        this.toasts.show(
          'The system does not let Overdrive use the microphone. Allow it in the privacy settings: on macOS, System Settings → Privacy & Security → Microphone.',
          'error',
        );
      } else {
        this.toasts.showFailure(error);
      }
      return;
    }
    this.dictation.set('recording');
    this.recordingSeconds.set(0);
    this.recordingTimer = setInterval(() => {
      this.recordingSeconds.update((seconds) => seconds + 1);
      if (this.recordingSeconds() >= MAXIMUM_DICTATION_SECONDS) {
        void this.finishDictation();
      }
    }, 1000);
  }

  private async finishDictation(): Promise<void> {
    clearInterval(this.recordingTimer);
    this.dictation.set('transcribing');
    this.level.set(0);
    try {
      const recording = await this.recorder.stop();
      const text = recording ? await this.dictationStore.transcribe(recording) : '';
      if (text) {
        this.insertAtCursor(text);
      }
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.dictation.set('idle');
    }
  }

  private async cancelDictation(): Promise<void> {
    clearInterval(this.recordingTimer);
    await this.recorder.cancel();
    this.level.set(0);
    this.dictation.set('idle');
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
    if (event.key === 'Escape' && this.dictation() === 'recording') {
      event.preventDefault();
      event.stopPropagation();
      void this.cancelDictation();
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

  /** Writes the suggested message in the field, to change or send. */
  protected takeSuggestion(): void {
    this.restore(this.promptSuggestion());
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
    void this.load(trigger);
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
      const limit = trigger.query ? COMMAND_SUGGESTION_LIMIT : SUGGESTION_LIMIT;
      return rankCommands(this.knownCommands(), trigger.query, limit).map((command) => ({
        key: command.name,
        icon: command.source === 'skill' ? 'sparkle' : 'terminal',
        label: '/' + command.name,
        detail: command.argument,
        hint: command.description,
        insert: '/' + command.name,
        continues: false,
      }));
    }
    const outside = outsideQuery(trigger.query);
    if (outside) {
      const entries = this.folders.get(this.folderKey(outside.folder))?.list ?? [];
      return rankEntries(entries, outside.name, SUGGESTION_LIMIT).map((entry) =>
        this.fileSuggestion(outside.folder + entry, entry, outside.folder),
      );
    }
    const files = rankFiles(
      this.files?.of === this.taskId() ? this.files.list : [],
      trigger.query,
      SUGGESTION_LIMIT,
    );
    // At the top of the worktree, the folder above shows the way out of it.
    const paths = trigger.query === '' ? [PARENT_FOLDER, ...files] : files;
    return paths.map((path) => this.fileSuggestion(path, baseName(path), folderOf(path)));
  }

  private fileSuggestion(path: string, label: string, detail: string): Suggestion {
    const folder = path.endsWith('/');
    const mention = fileMention(path, '');
    return {
      key: path,
      icon: folder ? 'folder' : 'file',
      label,
      detail,
      hint: '',
      insert: mention,
      // Inside a folder, the completion goes on with its files.
      continues: folder && !mention.startsWith('@"'),
    };
  }

  private folderKey(folder: string): string {
    return `${this.taskId()}:${folder}`;
  }

  /** The agent the commands are read for: each conversation lists its own skills. */
  private commandsKey(): string {
    return `${this.taskId()}:${this.terminalId()}:${this.provider()}`;
  }

  /** The commands of the agent shown, empty until they are read. */
  private knownCommands(): Command[] {
    return this.commands?.of === this.commandsKey() ? this.commands.list : [];
  }

  /**
   * Reads the commands, the files, or the entries of a folder outside the
   * worktree, again when they may have changed: the agent tells its skills
   * once it receives a first message.
   */
  private async load(trigger: CompletionTrigger): Promise<void> {
    const kind = trigger.kind;
    const commandsOf = this.commandsKey();
    const outside = kind === 'file' ? outsideQuery(trigger.query) : undefined;
    if (outside) {
      await this.loadFolder(outside.folder);
      return;
    }
    const stale =
      kind === 'command'
        ? this.commands?.of !== commandsOf ||
          Date.now() - this.commands.readAt > COMPLETIONS_LIFETIME_MILLISECONDS
        : this.files?.of !== this.taskId() ||
          Date.now() - this.files.readAt > COMPLETIONS_LIFETIME_MILLISECONDS;
    if (!stale || this.loading()) {
      return;
    }
    this.loading.set(true);
    try {
      if (kind === 'command') {
        const list =
          (await ConversationsService.Commands(
            this.taskId(),
            this.terminalId(),
            this.provider(),
          )) ?? [];
        this.commands = { of: commandsOf, list, readAt: Date.now() };
      } else {
        const taskId = this.taskId();
        const list = (await ConversationsService.Files(taskId)) ?? [];
        this.files = { of: taskId, list, readAt: Date.now() };
      }
    } catch (error) {
      this.toasts.showFailure(error);
      // A failure is not retried at every key, only once the list would be stale.
      if (kind === 'command') {
        this.commands = { of: commandsOf, list: [], readAt: Date.now() };
      } else {
        this.files = { of: this.taskId(), list: [], readAt: Date.now() };
      }
    } finally {
      this.loading.set(false);
    }
    this.refreshSuggestions();
  }

  /** Reads the entries of a folder outside the worktree, such as "../". */
  private async loadFolder(folder: string): Promise<void> {
    const key = this.folderKey(folder);
    const cached = this.folders.get(key);
    const stale = !cached || Date.now() - cached.readAt > COMPLETIONS_LIFETIME_MILLISECONDS;
    // Typing ".." names no folder yet: it only offers the one above.
    if (folder === '' || !stale || this.loading()) {
      return;
    }
    this.loading.set(true);
    let list: string[] = [];
    try {
      list = (await ConversationsService.FolderEntries(this.taskId(), folder)) ?? [];
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.loading.set(false);
    }
    this.folders.set(key, { list, readAt: Date.now() });
    this.refreshSuggestions();
  }

  /** Shows the suggestions of what is typed now, which may need another list. */
  private refreshSuggestions(): void {
    const trigger = this.trigger();
    if (trigger) {
      this.suggestions.set(this.suggestionsFor(trigger));
      void this.load(trigger);
    }
  }

  /** Whether there is something to send, its images saved. */
  protected readonly canSend = computed(
    () =>
      !this.disabled() &&
      !this.held() &&
      (this.text().trim() !== '' || this.attachments().length > 0) &&
      this.attachments().every((attachment) => attachment.path !== ''),
  );

  /** Sends without waiting for the turn to end, or as usual when none runs. */
  private sendNow(): void {
    const empty = this.text().trim() === '' && this.attachments().length === 0;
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
    const paths = this.attachments().map((attachment) =>
      attachedPath(attachment.path, onWindows()),
    );
    const message = [this.text().trim(), ...paths].filter(Boolean).join(' ');
    (now ? this.sentNow : this.sent).emit(message);
    if (opensInTerminal(message, this.knownCommands())) {
      this.terminalNeeded.emit();
    }
    this.attachments().forEach((attachment) => URL.revokeObjectURL(attachment.preview));
    this.attachments.set([]);
    this.closeSuggestions();
    this.text.set('');
    this.field().nativeElement.value = '';
    this.fitHeight();
  }

  protected removeAttachment(removed: Attachment): void {
    URL.revokeObjectURL(removed.preview);
    this.attachments.update((attachments) =>
      attachments.filter((attachment) => attachment !== removed),
    );
  }

  /**
   * The field takes text only: an image of the clipboard, such as a
   * screenshot, becomes an attachment, shown at once and saved to a file
   * the agent attaches when the message is sent.
   */
  protected pasteImage(event: ClipboardEvent): void {
    const data = event.clipboardData;
    const files = [...(data?.items ?? [])]
      .filter((item) => item.kind === 'file' && item.type.startsWith('image/'))
      .map((item) => item.getAsFile())
      .filter((file): file is File => file !== null);
    if (files.length === 0 || data?.getData('text/plain') || !inDesktopHost()) {
      return;
    }
    event.preventDefault();
    files.forEach((file) => void this.attach(file));
  }

  private async attach(file: File): Promise<void> {
    const attachment: Attachment = { preview: URL.createObjectURL(file), path: '' };
    this.attachments.update((attachments) => [...attachments, attachment]);
    try {
      const path = await TerminalsService.SavePastedImage({
        data: await encodeBase64(file),
        mediaType: file.type,
      });
      this.attachments.update((attachments) =>
        attachments.map((current) => (current === attachment ? { ...current, path } : current)),
      );
      this.drafts.settle(attachment.preview, path);
    } catch (error) {
      this.removeAttachment(attachment);
      this.toasts.showFailure(error);
    }
  }

  /** Puts text where the cursor is, with a space on each side. */
  private insertAtCursor(inserted: string): void {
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

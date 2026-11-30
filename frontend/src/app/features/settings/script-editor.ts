import {
  Component,
  DestroyRef,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
} from '@angular/core';
import { Dialogs } from '@wailsio/runtime';
import { Scope, type Script } from '@backend/features/scripts';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ScriptsStore } from '@core/scripts/scripts-store';
import { ScriptRunner } from '@features/scripts/script-runner';
import { CodeEditor } from '@shared/code-editor';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const SAVE_DELAY_MILLISECONDS = 600;

const SCOPE_OPTIONS: SegmentOption<Scope>[] = [
  { value: Scope.ScopeWorkspace, label: 'In the workspace' },
  { value: Scope.ScopeGlobal, label: 'On its own' },
];

/** Edits one script: its name, where and in what it runs, and its code. Changes save on their own. */
@Component({
  selector: 'app-script-editor',
  imports: [TranslatePipe, CodeEditor, Icon, IconButton, SegmentedControl],
  template: `
    <div class="heading">
      <input
        class="text-input name"
        [attr.aria-label]="'Script name' | t"
        [placeholder]="'Start the API' | t"
        [value]="name()"
        (input)="change({ name: $any($event.target).value })"
      />
      <button
        type="button"
        class="button primary"
        [title]="'Run in the workspace on screen' | t"
        (click)="run()"
      >
        <app-icon name="play" [size]="12" /> {{ 'Run' | t }}
      </button>
      <app-icon-button icon="trash" label="Delete the script" tone="danger" (pressed)="remove()" />
    </div>

    <section class="code-section">
      <div class="code-toolbar">
        <span class="section-label">{{ 'Script code' | t }}</span>
        @if (missingInterpreter()) {
          <span class="warning">
            {{ '{name} is not installed on this computer.' | t: { name: interpreterName() } }}
          </span>
        }
        <button
          type="button"
          class="chip"
          [title]="'Interpreter of the script' | t"
          (click)="chooseInterpreter($event)"
        >
          <app-icon name="terminal" [size]="14" />
          {{ interpreterName() | t }}
          <app-icon name="chevronDown" [size]="10" />
        </button>
      </div>
      <app-code-editor
        class="code"
        [label]="'Script code' | t"
        [value]="content()"
        [language]="language()"
        (valueChange)="change({ content: $event })"
      />
      <p class="hint">
        {{ 'Run it from the scripts menu, or with' | t }} <kbd>&gt;</kbd>
        {{ 'in the command palette.' | t }}
      </p>
    </section>

    <!-- The assistant, which writes the code above. -->
    <ng-content />

    <section>
      <h4 class="card-title">{{ 'How it runs' | t }}</h4>
      <div class="card">
        <div class="row">
          <span class="row-text">
            <span class="row-label">{{ 'Where it runs' | t }}</span>
            <span class="row-hint">{{ scopeHint() | t }}</span>
          </span>
          <app-segmented-control
            [options]="scopeOptions"
            [value]="scope()"
            (valueChange)="change({ scope: $event })"
          />
        </div>
        <div class="row">
          <span class="row-text">
            <span class="row-label">{{ 'Folder the script runs in' | t }}</span>
            <span class="row-hint">{{ 'Empty runs it in the default folder.' | t }}</span>
          </span>
          <div class="folder">
            <input
              class="text-input monospace"
              [attr.aria-label]="'Folder the script runs in' | t"
              spellcheck="false"
              [placeholder]="directoryPlaceholder() | t"
              [value]="workingDirectory()"
              (input)="change({ workingDirectory: $any($event.target).value })"
            />
            <app-icon-button icon="folder" label="Choose a folder" (pressed)="chooseFolder()" />
          </div>
        </div>
        <label class="row">
          <span class="row-text">
            <span class="row-label">{{ 'Show its terminal while it runs' | t }}</span>
            <span class="row-hint">{{ 'Otherwise it runs out of sight.' | t }}</span>
          </span>
          <input
            type="checkbox"
            class="switch"
            [checked]="!hideTerminal()"
            (change)="change({ hideTerminal: !$any($event.target).checked })"
          />
        </label>
      </div>
    </section>
  `,
  styleUrl: './settings-card.css',
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-6);
      min-width: 0;
      min-height: 0;
    }
    .heading {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      min-width: 0;
    }
    .name {
      flex: 1;
      min-width: 0;
      font-weight: 600;
    }
    .code-section {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-3);
      min-height: 0;
    }
    .code-toolbar {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      min-width: 0;
    }
    .section-label {
      flex: 1;
      color: var(--color-text-strong);
      font-size: var(--text-sm);
      font-weight: 600;
    }
    .chip {
      display: inline-flex;
      flex: none;
      align-items: center;
      gap: var(--space-3);
      height: 28px;
      padding: 0 var(--space-4);
      border: 1px solid var(--color-border-strong);
      border-radius: var(--radius-md);
      background: var(--color-field);
      color: var(--color-text-strong);
      font-size: var(--text-sm);
      cursor: pointer;
    }
    .chip:hover {
      background: var(--color-hover);
    }
    .code {
      flex: 1;
      min-height: 220px;
    }
    .warning {
      color: var(--color-warning);
      font-size: var(--text-xs);
    }
    .hint {
      margin: 0;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    kbd {
      font-family: var(--font-mono);
    }
    .folder {
      display: flex;
      flex: 1 1 240px;
      align-items: center;
      gap: var(--space-3);
      min-width: 0;
      max-width: 420px;
    }
    .folder input {
      flex: 1;
      min-width: 0;
    }
  `,
})
export class ScriptEditor {
  readonly script = input.required<Script>();
  readonly deleted = output<void>();

  private readonly store = inject(ScriptsStore);
  private readonly runner = inject(ScriptRunner);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);

  /** The script as edited; it is saved a moment after the last change. */
  private readonly draft = signal<Script | undefined>(undefined);
  protected readonly name = computed(() => this.draft()?.name ?? '');
  protected readonly workingDirectory = computed(() => this.draft()?.workingDirectory ?? '');
  protected readonly content = computed(() => this.draft()?.content ?? '');
  protected readonly scopeOptions = SCOPE_OPTIONS;
  protected readonly hideTerminal = computed(() => this.draft()?.hideTerminal ?? false);
  protected readonly scope = computed(() =>
    this.draft()?.scope === Scope.ScopeGlobal ? Scope.ScopeGlobal : Scope.ScopeWorkspace,
  );
  protected readonly directoryPlaceholder = computed(() =>
    this.scope() === Scope.ScopeGlobal
      ? 'Runs in your home folder'
      : 'Runs in the workspace on screen',
  );
  protected readonly scopeHint = computed(() =>
    this.scope() === Scope.ScopeGlobal
      ? 'Runs in the scripts panel, seen from every workspace.'
      : 'Opens a tab in the workspace on screen.',
  );
  private readonly interpreter = computed(() =>
    this.store.interpreter(this.draft()?.interpreter ?? ''),
  );
  protected readonly interpreterName = computed(() => this.interpreter()?.displayName ?? 'Choose');
  protected readonly language = computed(() => this.interpreter()?.language ?? '');
  protected readonly missingInterpreter = computed(() => this.interpreter()?.available === false);
  private saveTimer?: ReturnType<typeof setTimeout>;

  constructor() {
    // Another script replaces the draft; its own saves do not.
    effect(() => {
      const script = this.script();
      untracked(() => {
        if (this.draft()?.id !== script.id) {
          this.flush();
          this.draft.set(script);
        }
      });
    });
    inject(DestroyRef).onDestroy(() => this.flush());
  }

  /** Replaces the code, saved as if typed. */
  replaceContent(content: string): void {
    this.change({ content });
  }

  /** The code as edited, which may not be saved yet. */
  currentContent(): string {
    return this.content();
  }

  protected change(changes: Partial<Script>): void {
    this.draft.update((draft) => (draft ? { ...draft, ...changes } : draft));
    clearTimeout(this.saveTimer);
    this.saveTimer = setTimeout(() => void this.save(), SAVE_DELAY_MILLISECONDS);
  }

  protected chooseInterpreter(event: MouseEvent): void {
    this.contextMenu.openBelow(
      event,
      this.store.availableInterpreters().map((interpreter) => ({
        label: interpreter.displayName,
        icon: interpreter.identifier === this.draft()?.interpreter ? 'check' : undefined,
        run: () => this.change({ interpreter: interpreter.identifier }),
      })),
    );
  }

  protected async chooseFolder(): Promise<void> {
    const path = await Dialogs.OpenFile({
      Title: 'Folder the script runs in',
      CanChooseDirectories: true,
      CanChooseFiles: false,
      ButtonText: 'Choose',
    });
    if (path && !Array.isArray(path)) {
      this.change({ workingDirectory: path });
    }
  }

  protected async run(): Promise<void> {
    await this.flush();
    const draft = this.draft();
    if (draft) {
      await this.runner.run(draft);
    }
  }

  protected async remove(): Promise<void> {
    const draft = this.draft();
    if (!draft) {
      return;
    }
    const confirmed = await this.confirmations.ask({
      title: `Delete ${draft.name}?`,
      message: 'The script is removed. This cannot be undone.',
      confirmLabel: 'Delete',
      tone: 'danger',
    });
    if (confirmed) {
      clearTimeout(this.saveTimer);
      this.saveTimer = undefined;
      await this.store.remove(draft.id);
      this.deleted.emit();
    }
  }

  /** Saves a pending change now. */
  private async flush(): Promise<void> {
    if (this.saveTimer !== undefined) {
      clearTimeout(this.saveTimer);
      await this.save();
    }
  }

  private async save(): Promise<void> {
    this.saveTimer = undefined;
    const draft = this.draft();
    if (!draft || draft.name.trim() === '') {
      return;
    }
    try {
      await this.store.save(draft);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

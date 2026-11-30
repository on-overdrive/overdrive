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
    <div class="row">
      <input
        class="text-input name"
        [attr.aria-label]="'Script name' | t"
        [placeholder]="'Start the API' | t"
        [value]="name()"
        (input)="change({ name: $any($event.target).value })"
      />
      <button
        type="button"
        class="button"
        [title]="'Run in the workspace on screen' | t"
        (click)="run()"
      >
        <app-icon name="play" [size]="12" /> {{ 'Run' | t }}
      </button>
      <app-icon-button icon="trash" label="Delete the script" tone="danger" (pressed)="remove()" />
    </div>
    <div class="row">
      <app-segmented-control
        [options]="scopeOptions"
        [value]="scope()"
        (valueChange)="change({ scope: $event })"
      />
      <span class="scope-hint">{{ scopeHint() }}</span>
    </div>
    <label class="toggle">
      <input
        type="checkbox"
        class="switch"
        [checked]="!hideTerminal()"
        (change)="change({ hideTerminal: !$any($event.target).checked })"
      />
      {{ 'Show its terminal while it runs' | t }}
    </label>
    <div class="row">
      <button type="button" class="chip" (click)="chooseInterpreter($event)">
        <app-icon name="terminal" [size]="14" />
        {{ interpreterName() }}
        <app-icon name="chevronDown" [size]="10" />
      </button>
    </div>
    <div class="field">
      <span class="field-label">{{ 'Folder the script runs in' | t }}</span>
      <div class="row">
        <input
          class="text-input monospace directory"
          [attr.aria-label]="'Folder the script runs in' | t"
          spellcheck="false"
          [placeholder]="
            scope() === 'global' ? 'Runs in your home folder' : 'Runs in the workspace on screen'
          "
          [value]="workingDirectory()"
          (input)="change({ workingDirectory: $any($event.target).value })"
        />
        <app-icon-button icon="folder" label="Choose a folder" (pressed)="chooseFolder()" />
      </div>
    </div>
    @if (missingInterpreter()) {
      <p class="warning">{{ interpreterName() }} is not installed on this computer.</p>
    }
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
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
      min-width: 0;
      min-height: 0;
    }
    .row {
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
    .directory {
      flex: 1;
      min-width: 0;
    }
    .toggle {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: var(--space-3);
      color: var(--color-text-strong);
      font-size: var(--text-sm);
    }
    .scope-hint {
      min-width: 0;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    .chip {
      display: inline-flex;
      flex: none;
      align-items: center;
      gap: var(--space-3);
      height: 32px;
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
      margin: 0;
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
      this.store.interpreters().map((interpreter) => ({
        label: interpreter.displayName,
        icon: interpreter.identifier === this.draft()?.interpreter ? 'check' : undefined,
        hint: interpreter.available ? undefined : 'not installed',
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

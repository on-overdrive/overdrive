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
import { CodeEditor } from '@shared/code-editor/code-editor';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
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
  templateUrl: './script-editor.html',
  styleUrls: ['../settings-card.css', './script-editor.css'],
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
      ? 'Runs in the scripts panel, seen from every workspace'
      : 'Opens a tab in the workspace on screen',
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

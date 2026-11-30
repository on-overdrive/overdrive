import { Component, computed, inject, input, output, signal } from '@angular/core';
import { Service as TasksService } from '@backend/features/tasks';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ScriptsStore } from '@core/scripts/scripts-store';
import { onWindows } from '@core/runtime/desktop-host';
import { CodeEditor } from '@shared/code-editor';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The shell a hook without an interpreter runs in: PowerShell on Windows, the login shell elsewhere. */
const DEFAULT_SHELL = 'Default shell';

/** Pause after the last key stroke before the hook is saved. */
const SAVE_DELAY_MILLISECONDS = 600;

/** The script run after a worktree is created, for one project or all of them. */
@Component({
  selector: 'app-worktree-hook-card',
  imports: [TranslatePipe, CodeEditor, Icon],
  template: `
    <header>
      <ng-content select="[hook-icon]" />
      <span class="title">{{ title() }}</span>
      @if (saved()) {
        <span class="saved">{{ 'Saved' | t }}</span>
      }
      <button
        type="button"
        class="chip"
        [title]="'Interpreter of the hook' | t"
        (click)="chooseInterpreter($event)"
      >
        <app-icon name="terminal" [size]="14" />
        {{ interpreterName() | t }}
        <app-icon name="chevronDown" [size]="10" />
      </button>
    </header>
    @if (missingInterpreter()) {
      <p class="warning">
        {{ '{name} is not installed on this computer.' | t: { name: interpreterName() } }}
      </p>
    }
    <app-code-editor
      [label]="'Worktree hook of {scope}' | t: { scope: (title() | t) }"
      [language]="language()"
      [value]="script()"
      (valueChange)="change($event)"
    />
    @if (repositoryScript(); as repositoryScript) {
      <p class="then">
        {{ 'Then' | t }} <span class="monospace">overdrive.yaml</span> {{ 'runs' | t }}
        <code>{{ repositoryScript }}</code>
      </p>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
      padding: var(--space-5) var(--space-6);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-surface);
    }
    header {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }
    .title {
      flex: 1;
      color: var(--color-text-strong);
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
    .warning {
      margin: 0;
      color: var(--color-warning);
      font-size: var(--text-sm);
    }
    .saved {
      color: var(--color-success);
      font-size: var(--text-sm);
    }
    app-code-editor {
      height: 96px;
    }
    .then {
      margin: 0;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
    code {
      font-family: var(--font-mono);
      font-size: var(--text-sm);
      white-space: pre-wrap;
    }
  `,
})
export class WorktreeHookCard {
  /** The project of the hook; empty for every project. */
  readonly projectId = input('');
  readonly title = input.required<string>();
  readonly script = input('');
  readonly repositoryScript = input('');
  /** The interpreter of the hook; empty runs it in the default shell. */
  readonly interpreter = input('');
  readonly edited = output<string>();
  readonly interpreterChanged = output<string>();

  private readonly toasts = inject(ToastStore);
  private readonly scripts = inject(ScriptsStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly chosen = computed(() => this.scripts.interpreter(this.interpreter()));
  protected readonly interpreterName = computed(() => this.chosen()?.displayName ?? DEFAULT_SHELL);
  protected readonly language = computed(
    () => this.chosen()?.language ?? (onWindows() ? 'powershell' : 'shell'),
  );
  protected readonly missingInterpreter = computed(() => this.chosen()?.available === false);
  protected readonly saved = signal(false);
  private timer: ReturnType<typeof setTimeout> | undefined;

  protected change(script: string): void {
    this.saved.set(false);
    this.edited.emit(script);
    clearTimeout(this.timer);
    this.timer = setTimeout(() => void this.save(script), SAVE_DELAY_MILLISECONDS);
  }

  protected chooseInterpreter(event: MouseEvent): void {
    const choose = (identifier: string) => () => void this.saveInterpreter(identifier);
    this.contextMenu.openBelow(event, [
      {
        label: DEFAULT_SHELL,
        icon: this.interpreter() === '' ? 'check' : undefined,
        run: choose(''),
      },
      {},
      ...this.scripts.interpreters().map((interpreter) => ({
        label: interpreter.displayName,
        icon: interpreter.identifier === this.interpreter() ? ('check' as const) : undefined,
        hint: interpreter.available ? undefined : 'not installed',
        run: choose(interpreter.identifier),
      })),
    ]);
  }

  private async saveInterpreter(interpreter: string): Promise<void> {
    try {
      await TasksService.SetWorktreeHookInterpreter(this.projectId(), interpreter);
      this.interpreterChanged.emit(interpreter);
      this.saved.set(true);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  private async save(script: string): Promise<void> {
    try {
      await TasksService.SetWorktreeHook(this.projectId(), script);
      this.saved.set(true);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

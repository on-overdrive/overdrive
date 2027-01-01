import { Component, computed, inject, input, output, signal } from '@angular/core';
import { Service as TasksService } from '@backend/features/tasks';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ScriptsStore } from '@core/scripts/scripts-store';
import { onWindows } from '@core/runtime/desktop-host';
import { CodeEditor } from '@shared/code-editor/code-editor';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The shell a hook without an interpreter runs in: PowerShell on Windows, the login shell elsewhere. */
const DEFAULT_SHELL = 'Default shell';

/** Pause after the last key stroke before the hook is saved. */
const SAVE_DELAY_MILLISECONDS = 600;

/** The script run after a worktree is created, for one project or all of them. */
@Component({
  selector: 'app-worktree-hook-card',
  imports: [TranslatePipe, CodeEditor, Icon],
  templateUrl: './worktree-hook-card.html',
  styleUrl: './worktree-hook-card.css',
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
      ...this.scripts.availableInterpreters().map((interpreter) => ({
        label: interpreter.displayName,
        icon: interpreter.identifier === this.interpreter() ? ('check' as const) : undefined,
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

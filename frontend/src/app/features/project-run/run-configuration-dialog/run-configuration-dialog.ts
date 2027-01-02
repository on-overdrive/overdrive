import {
  Component,
  computed,
  effect,
  ElementRef,
  inject,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { type Task } from '@backend/domain';
import { Service as ProjectRunsService, type Suggestion } from '@backend/features/projectruns';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';
import { onWindows } from '@core/runtime/desktop-host';
import { ScriptsStore } from '@core/scripts/scripts-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { AssistantPanel } from '@features/settings/assistant-panel/assistant-panel';
import { CodeEditor } from '@shared/code-editor/code-editor';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ProjectChecksStore } from '../project-checks-store';
import { ProjectRunStore } from '../project-run-store';

/** The interpreter of a command without one: PowerShell on Windows, the login shell elsewhere. */
const DEFAULT_SHELL = 'Default shell';

/** Sets the command that runs a project, guessed from its files or written by the default agent. */
@Component({
  selector: 'app-run-configuration-dialog',
  imports: [TranslatePipe, DialogFrame, CodeEditor, Icon, AssistantPanel],
  templateUrl: './run-configuration-dialog.html',
  styleUrl: './run-configuration-dialog.css',
})
export class RunConfigurationDialog {
  protected readonly runs = inject(ProjectRunStore);
  private readonly projects = inject(ProjectsStore);
  private readonly projectChecks = inject(ProjectChecksStore);
  private readonly scripts = inject(ScriptsStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly toasts = inject(ToastStore);
  protected readonly defaultShell = DEFAULT_SHELL;
  protected readonly task = this.runs.configuring;
  protected readonly command = signal('');
  /** The command that tells whether the work of an agent is good. */
  protected readonly checks = signal('');
  private readonly checksField = viewChild<ElementRef<HTMLInputElement>>('checksField');
  protected readonly interpreter = signal('');
  protected readonly suggestion = signal<Suggestion | undefined>(undefined);
  /** An agent in a sandbox wrote the command, and the user has not saved it. */
  protected readonly unchecked = signal(false);
  protected readonly saving = signal(false);
  /** Whether the saved command is on screen, the script a fix starts from. */
  protected readonly loaded = signal(false);
  protected readonly projectName = computed(
    () => this.projects.find(this.task()?.projectId ?? '')?.name ?? '',
  );
  private readonly chosen = computed(() => this.scripts.interpreter(this.interpreter()));
  protected readonly interpreterName = computed(() => this.chosen()?.displayName ?? DEFAULT_SHELL);
  protected readonly language = computed(
    () => this.chosen()?.language ?? (onWindows() ? 'powershell' : 'shell'),
  );

  constructor() {
    const task = this.task();
    if (task) {
      void this.load(task);
    }
    effect(() => {
      // Once read and on screen; the focus brings the field in view too.
      if (this.loaded() && untracked(this.runs.checksWanted)) {
        this.checksField()?.nativeElement.focus();
      }
    });
  }

  private async load(task: Task): Promise<void> {
    try {
      const [configuration, checks] = await Promise.all([
        ProjectRunsService.Configuration(task.projectId, task.worktreePath),
        this.projectChecks.load(task.projectId),
      ]);
      this.checks.set(checks);
      this.interpreter.set(configuration.interpreter);
      this.suggestion.set(configuration.suggestion);
      this.unchecked.set(configuration.unchecked);
      this.command.set(configuration.command || configuration.suggestion.command);
      this.loaded.set(true);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected chooseInterpreter(event: MouseEvent): void {
    this.contextMenu.openBelow(event, [
      {
        label: DEFAULT_SHELL,
        icon: this.interpreter() === '' ? 'check' : undefined,
        run: () => this.interpreter.set(''),
      },
      {},
      ...this.scripts.availableInterpreters().map((interpreter) => ({
        label: interpreter.displayName,
        icon: interpreter.identifier === this.interpreter() ? ('check' as const) : undefined,
        run: () => this.interpreter.set(interpreter.identifier),
      })),
    ]);
  }

  protected async save(task: Task, andRun: boolean): Promise<void> {
    this.saving.set(true);
    try {
      await ProjectRunsService.Save({
        projectId: task.projectId,
        command: this.command(),
        interpreter: this.interpreter(),
        suggestion: { command: '', framework: '' },
        unchecked: false,
      });
      await this.projectChecks.save(task.projectId, this.checks());
    } catch (error) {
      this.toasts.showFailure(error);
      this.saving.set(false);
      return;
    }
    this.close();
    if (andRun) {
      await this.runs.start(task);
    }
  }

  protected close(): void {
    this.runs.configuring.set(undefined);
    this.runs.repairing.set('');
    this.runs.checksWanted.set(false);
  }
}

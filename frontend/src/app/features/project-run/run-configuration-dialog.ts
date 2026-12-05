import { Component, computed, inject, signal } from '@angular/core';
import { type Task } from '@backend/domain';
import { Service as ProjectRunsService, type Suggestion } from '@backend/features/projectruns';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';
import { onWindows } from '@core/runtime/desktop-host';
import { ScriptsStore } from '@core/scripts/scripts-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { AssistantPanel } from '@features/settings/assistant-panel';
import { CodeEditor } from '@shared/code-editor';
import { DialogFrame } from '@shared/dialog-frame';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ProjectRunStore } from './project-run-store';

/** The interpreter of a command without one: PowerShell on Windows, the login shell elsewhere. */
const DEFAULT_SHELL = 'Default shell';

/** Sets the command that runs a project, guessed from its files or written by the default agent. */
@Component({
  selector: 'app-run-configuration-dialog',
  imports: [TranslatePipe, DialogFrame, CodeEditor, Icon, AssistantPanel],
  template: `
    @if (task(); as task) {
      <app-dialog-frame
        [title]="'Run {project}' | t: { project: projectName() }"
        [width]="640"
        (closed)="close()"
      >
        <p class="field-hint">
          {{
            'The command runs in a Run tab of the workspace, in its folder, until you stop it.' | t
          }}
        </p>
        <div class="toolbar">
          <span class="field-label">{{ 'Run command' | t }}</span>
          @if (suggestion(); as suggestion) {
            @if (suggestion.command && suggestion.command !== command()) {
              <button type="button" class="link" (click)="command.set(suggestion.command)">
                {{
                  'Use {command} ({framework})'
                    | t: { command: suggestion.command, framework: suggestion.framework }
                }}
              </button>
            }
          }
          <span class="spacer"></span>
          <button
            type="button"
            class="chip"
            [title]="'Interpreter of the command' | t"
            (click)="chooseInterpreter($event)"
          >
            <app-icon name="terminal" [size]="14" />
            {{ interpreterName() | t }}
            <app-icon name="chevronDown" [size]="10" />
          </button>
        </div>
        <app-code-editor
          [label]="'Run command' | t"
          [language]="language()"
          [value]="command()"
          (valueChange)="command.set($event)"
        />
        <app-assistant-panel
          kind="runCommand"
          [current]="command()"
          [interpreter]="interpreterName() === defaultShell ? '' : interpreterName()"
          [projectId]="task.projectId"
          [failedTerminalId]="loaded() ? runs.repairing() : ''"
          (accepted)="command.set($event)"
        />
        <ng-container dialog-footer>
          <button type="button" class="button" (click)="close()">{{ 'Cancel' | t }}</button>
          <button type="button" class="button" [disabled]="saving()" (click)="save(task, false)">
            {{ 'Save' | t }}
          </button>
          <button
            type="button"
            class="button primary"
            [disabled]="saving() || !command().trim()"
            (click)="save(task, true)"
          >
            <app-icon name="play" [size]="12" /> {{ 'Save and run' | t }}
          </button>
        </ng-container>
      </app-dialog-frame>
    }
  `,
  styles: `
    .toolbar {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }
    .spacer {
      flex: 1;
    }
    .link {
      padding: 0;
      border: none;
      background: none;
      color: var(--color-accent);
      font-family: var(--font-mono);
      font-size: var(--text-sm);
      cursor: pointer;
    }
    .chip {
      display: inline-flex;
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
    app-code-editor {
      height: 120px;
    }
    p {
      margin: 0;
    }
  `,
})
export class RunConfigurationDialog {
  protected readonly runs = inject(ProjectRunStore);
  private readonly projects = inject(ProjectsStore);
  private readonly scripts = inject(ScriptsStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly toasts = inject(ToastStore);
  protected readonly defaultShell = DEFAULT_SHELL;
  protected readonly task = this.runs.configuring;
  protected readonly command = signal('');
  protected readonly interpreter = signal('');
  protected readonly suggestion = signal<Suggestion | undefined>(undefined);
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
  }

  private async load(task: Task): Promise<void> {
    try {
      const configuration = await ProjectRunsService.Configuration(
        task.projectId,
        task.worktreePath,
      );
      this.interpreter.set(configuration.interpreter);
      this.suggestion.set(configuration.suggestion);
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
      });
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
  }
}

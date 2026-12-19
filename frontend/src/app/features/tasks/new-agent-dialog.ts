import { Component, computed, inject, linkedSignal, signal } from '@angular/core';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { ACCOUNT_PROVIDER, ClaudeAccountsStore } from '@core/workspace/claude-accounts-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { DialogFrame } from '@shared/dialog-frame';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';
import { AgentPicker } from './agent-picker';
import { AgentStarter } from './agent-starter';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Starts an agent in an existing workspace, such as the main one. */
@Component({
  selector: 'app-new-agent-dialog',
  imports: [TranslatePipe, DialogFrame, AgentPicker, SelectMenu],
  template: `
    @if (task(); as task) {
      <app-dialog-frame
        [title]="'New agent in {task}' | t: { task: task.title }"
        [width]="520"
        (closed)="close()"
      >
        @if (agents.usable().length > 1) {
          <app-agent-picker [providers]="agents.usable()" [(value)]="providerIdentifier" />
        }
        @if (choosesAccount()) {
          <div class="field">
            <span class="field-label">{{ 'Claude account' | t }}</span>
            <app-select-menu
              [label]="'Claude account' | t"
              [options]="accountOptions()"
              [(value)]="account"
            />
          </div>
        }
        <p class="field-hint">
          {{ 'The agent works in' | t }} <span class="monospace">{{ task.worktreePath }}</span>.
        </p>
        <ng-container dialog-footer>
          <button type="button" class="button" (click)="close()">{{ 'Cancel' | t }}</button>
          <button
            type="button"
            class="button primary"
            [disabled]="!providerIdentifier() || starting()"
            (click)="start()"
          >
            {{ (starting() ? 'Starting…' : 'Start the agent') | t }}
          </button>
        </ng-container>
      </app-dialog-frame>
    }
  `,
  styles: `
    .field {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
    }
    app-select-menu {
      width: 100%;
    }
    p {
      margin: 0;
    }
  `,
})
export class NewAgentDialog {
  private readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  private readonly claudeAccounts = inject(ClaudeAccountsStore);
  private readonly starter = inject(AgentStarter);
  private readonly toasts = inject(ToastStore);
  protected readonly agents = inject(AgentsStore);

  protected readonly task = computed(() =>
    this.tasks.tasks().find((task) => task.id === this.selection.taskIdForNewAgent()),
  );
  /** The agent of the workspace when still usable, else the default one. */
  protected readonly providerIdentifier = signal(
    this.agents.usable().some((agent) => agent.identifier === this.task()?.providerIdentifier)
      ? (this.task()?.providerIdentifier ?? '')
      : this.agents.defaultProvider(),
  );
  /** The Claude account can be chosen only once the user added one. */
  protected readonly choosesAccount = computed(
    () => this.claudeAccounts.configured() && this.providerIdentifier() === ACCOUNT_PROVIDER,
  );
  protected readonly accountOptions = computed<SelectMenuOption<string>[]>(() =>
    this.claudeAccounts
      .accounts()
      .map((account) => ({ value: account.identifier, label: account.name })),
  );
  /** The account of the new agent: that of the project at first. */
  protected readonly account = linkedSignal(() => {
    const projectId = this.task()?.projectId;
    const project = this.projects.projects().find((candidate) => candidate.id === projectId);
    return this.claudeAccounts.resolve(project?.claudeAccount ?? '');
  });
  protected readonly starting = signal(false);

  protected async start(): Promise<void> {
    const task = this.task();
    if (!task) {
      return;
    }
    this.starting.set(true);
    try {
      await this.starter.start(
        task,
        this.providerIdentifier(),
        this.choosesAccount() ? this.account() : null,
      );
      this.close();
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.starting.set(false);
    }
  }

  protected close(): void {
    this.selection.closeNewAgent();
  }
}

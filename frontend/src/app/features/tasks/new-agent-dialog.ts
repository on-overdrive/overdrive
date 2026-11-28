import { Component, computed, inject, signal } from '@angular/core';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';
import { DialogFrame } from '@shared/dialog-frame';
import { AgentPicker } from './agent-picker';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Starts an agent in an existing workspace, such as the main one. */
@Component({
  selector: 'app-new-agent-dialog',
  imports: [TranslatePipe, DialogFrame, AgentPicker],
  template: `
    @if (task(); as task) {
      <app-dialog-frame
        [title]="'New agent in {task}' | t: { task: task.title }"
        [width]="520"
        (closed)="close()"
      >
        <app-agent-picker [providers]="agents.providers()" [(value)]="providerIdentifier" />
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
    p {
      margin: 0;
    }
  `,
})
export class NewAgentDialog {
  private readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly toasts = inject(ToastStore);
  protected readonly agents = inject(AgentsStore);

  protected readonly task = computed(() =>
    this.tasks.tasks().find((task) => task.id === this.selection.taskIdForNewAgent()),
  );
  protected readonly providerIdentifier = signal(
    this.task()?.providerIdentifier || this.agents.defaultProvider(),
  );
  protected readonly starting = signal(false);

  protected async start(): Promise<void> {
    const task = this.task();
    if (!task) {
      return;
    }
    this.starting.set(true);
    try {
      const provider = this.providerIdentifier();
      this.selection.select(task.id);
      const terminalId = await this.layouts.openAgentTab(
        task.id,
        this.agents.displayName(provider),
        provider,
      );
      await this.tasks.startAgent(task.id, terminalId, provider, false);
      await this.terminalStates.refresh(terminalId);
      this.agents.rememberDefault(provider);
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

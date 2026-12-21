import { Component, computed, inject, linkedSignal, signal } from '@angular/core';
import { Action, Decision } from '@backend/features/sshconnections';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { ToastStore } from '@core/notifications/toast-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** What each action asks, as the prompt says it. */
const ACTION_QUESTIONS: Record<Action, string> = {
  [Action.$zero]: 'wants to use {connection}',
  [Action.ActionRun]: 'wants to run a command on {connection}',
  [Action.ActionUpload]: 'wants to upload to {connection}',
  [Action.ActionDownload]: 'wants to download from {connection}',
  [Action.ActionForward]: 'wants to forward a port of {connection}',
};

/**
 * The oldest request of an agent to use an SSH connection, with what the
 * agent asks and why, and the answers: deny, once, for the task, for the
 * project. The agent waits until the user answers.
 */
@Component({
  selector: 'app-ssh-access-prompt',
  imports: [TranslatePipe, Icon],
  templateUrl: './ssh-access-prompt.html',
  styleUrl: './ssh-access-prompt.css',
})
export class SSHAccessPrompt {
  private readonly store = inject(SSHConnectionsStore);
  private readonly tasks = inject(TasksStore);
  private readonly actions = inject(WorkspaceActions);
  private readonly toasts = inject(ToastStore);
  protected readonly questions = ACTION_QUESTIONS;
  protected readonly deny = Decision.DecisionDeny;
  protected readonly once = Decision.DecisionOnce;
  protected readonly task = Decision.DecisionTask;
  protected readonly project = Decision.DecisionProject;
  protected readonly busy = signal(false);
  protected readonly request = computed(() => this.store.requests()[0]);
  /** Whether the request on screen waits for a password or a passphrase. */
  protected readonly needsSecret = computed(() => {
    const request = this.request();
    return !!request && (request.needsPassword || request.needsPassphrase);
  });
  /** The password or the passphrase typed for the request on screen. */
  protected readonly password = linkedSignal({
    source: () => this.request()?.id,
    computation: () => '',
  });
  protected readonly answerable = computed(
    () => !this.busy() && (!this.needsSecret() || this.password() !== ''),
  );
  protected readonly count = computed(() => this.store.requests().length);

  protected async decide(decision: Decision): Promise<void> {
    const request = this.request();
    if (!request) {
      return;
    }
    this.busy.set(true);
    try {
      await this.store.decide(request.id, decision, decision === this.deny ? '' : this.password());
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.busy.set(false);
    }
  }

  protected openTask(taskId: string): void {
    const task = this.tasks.tasks().find((candidate) => candidate.id === taskId);
    if (task) {
      void this.actions.jumpTo(task);
    }
  }
}

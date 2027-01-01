import { inject, Injectable, signal } from '@angular/core';
import type { Task } from '@backend/domain';
import {
  Owner,
  Service as WorkflowsService,
  type Stage,
  type Workflow,
} from '@backend/features/workflows';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore, type ToastAction } from '@core/notifications/toast-store';
import { ResumeGuard } from '@core/workspace/resume-guard';
import { I18nStore } from '@shared/i18n/i18n-store';
import { withStageNames } from './stage-mentions';

/** Gives the messages of the user, and the instructions of the stages, to the agents. */
@Injectable({ providedIn: 'root' })
export class InstructionsStore {
  private readonly confirmations = inject(ConfirmationStore);
  private readonly resumeGuard = inject(ResumeGuard);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  readonly sending = signal(false);

  /**
   * Sends a message to the agents of tasks. Returns the tasks that did not get
   * it. The confirmation offers the action, such as to read the answer.
   */
  async send(tasks: readonly Task[], message: string, action?: ToastAction): Promise<Task[]> {
    this.sending.set(true);
    const missed: Task[] = [];
    for (const task of tasks) {
      try {
        if (!(await this.tell(task.id, message))) {
          missed.push(task);
        }
      } catch (error) {
        missed.push(task);
        this.toasts.showFailure(error);
      }
    }
    this.sending.set(false);
    const told = tasks.filter((task) => !missed.includes(task));
    if (told.length > 0) {
      const names = told.map((task) => task.title).join(', ');
      this.toasts.show(this.i18n.t('Sent to {names}', { names }), 'success', action);
    }
    return missed;
  }

  /** Offers to send its instruction to the agent of a task the user moved to a stage of a workflow. */
  async offer(task: Task, stage: Stage, workflow: Workflow): Promise<void> {
    const instruction = withStageNames(stage.instruction.trim(), workflow.stages ?? []);
    if (!instruction || stage.final || stage.owner !== Owner.OwnerAgent) {
      return;
    }
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t('Send the instruction of the stage {stage}?', { stage: stage.name }),
      message: this.i18n.t('The agent of {task} gets: “{instruction}”', {
        task: task.title,
        instruction,
      }),
      confirmLabel: 'Send',
      tone: 'primary',
    });
    if (confirmed) {
      await this.send([task], instruction);
    }
  }

  /**
   * Gives a message to the agent of a task, resumed if need be, and puts the
   * task in a stage with it when there is one. Reports false when the user
   * would rather not resume the agent.
   */
  async tell(taskId: string, message: string, stageId = ''): Promise<boolean> {
    let startFresh = false;
    if (!(await WorkflowsService.AgentRuns(taskId))) {
      const decision = await this.resumeGuard.decide({
        taskId,
        terminalId: '',
        providerIdentifier: '',
        sessionId: '',
      });
      if (decision === 'cancel') {
        return false;
      }
      startFresh = decision === 'startFresh';
    }
    await WorkflowsService.Instruct({ taskId, message, startFresh, stageId });
    return true;
  }
}

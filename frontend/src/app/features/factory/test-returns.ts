import { inject, Injectable, signal } from '@angular/core';
import type { Stage } from '@backend/features/workflows';
import { ToastStore } from '@core/notifications/toast-store';
import { ChangeRequests } from './change-requests';
import { FactoryStore } from './factory-store';
import type { FactoryTask } from './factory-task';
import { InstructionsStore } from './instructions-store';
import { TestListsStore } from './test-lists-store';

/** What the agent is told first: the backend adds the cases, their notes and screenshots. */
const REQUEST = 'The user tested your work and some cases fail: they are listed below.';

/** Sends a task back to the stage of its agent with the cases that fail. */
@Injectable({ providedIn: 'root' })
export class TestReturns {
  private readonly requests = inject(ChangeRequests);
  private readonly factory = inject(FactoryStore);
  private readonly instructions = inject(InstructionsStore);
  private readonly lists = inject(TestListsStore);
  private readonly toasts = inject(ToastStore);

  readonly sending = signal(false);

  /** The stage whose agent fixes what fails; undefined when the task has nowhere to go back to. */
  stageOf(taskId: string): Stage | undefined {
    const request = this.requests.of(taskId);
    const workflowId = this.factory.entryOf(taskId)?.workflowId;
    const workflow = this.factory.workflows().find(({ id }) => id === workflowId);
    return workflow?.stages?.find(({ id }) => id === request?.stageId);
  }

  async send({ task }: FactoryTask): Promise<void> {
    const request = this.requests.of(task.id);
    if (!request || this.sending()) {
      return;
    }
    this.sending.set(true);
    try {
      // A note just typed goes with the others.
      await this.lists.whenSaved();
      const message = `${REQUEST} ${request.note}`;
      if (await this.instructions.tell(task.id, message, request.stageId)) {
        request.sent();
      }
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.sending.set(false);
    }
  }
}

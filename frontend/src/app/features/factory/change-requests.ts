import { inject, Injectable } from '@angular/core';
import { Owner } from '@backend/features/workflows';
import { changesReturn } from './factory-task';
import { FactoryStore } from './factory-store';

/** What asking an agent for changes does to its task. */
export interface ChangeRequest {
  /** What the agent is told after the request. */
  note: string;
  /** The stage whose agent makes the changes. */
  stageId: string;
  /** Shows the task there, once its agent has the request. */
  sent: () => void;
}

/** Sends a task the user reviews back to the stage of its agent when they ask for changes. */
@Injectable({ providedIn: 'root' })
export class ChangeRequests {
  private readonly store = inject(FactoryStore);

  /** Returns nothing for a task its agent works on, or has nowhere to go back to. */
  of(taskId: string): ChangeRequest | undefined {
    const entry = this.store.entryOf(taskId);
    if (!entry || (entry.owner !== Owner.OwnerHuman && !entry.stage.final)) {
      return undefined;
    }
    const workflow = this.store.workflows().find(({ id }) => id === entry.workflowId);
    const back = changesReturn(workflow, entry.stage.id);
    if (!back) {
      return undefined;
    }
    const { stage, next } = back;
    return {
      note:
        `The task is back in the stage “${stage.name}” of its workflow, which is yours. ` +
        `Once the changes are done, finish that stage with the \`stage_finish\` tool ` +
        `(or run \`"$OVERDRIVE_CLI" stage finish "${stage.name}" --next "${next.name}"\`), ` +
        `with “${next.name}” as the next stage.`,
      stageId: stage.id,
      sent: () => void this.store.putIn(entry, entry.workflowId, stage.id),
    };
  }
}

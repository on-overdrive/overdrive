import { computed, inject, Injectable } from '@angular/core';
import {
  Service as WorkflowsService,
  type AgentChoice,
  type Stage,
} from '@backend/features/workflows';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { FactoryStore } from './factory-store';
import { entryStage, stageAgent, type FactoryTask } from './factory-task';

/** Where the task being created goes once it exists. */
interface Destination {
  workflowId: string;
  stageId: string;
}

/** Creates tasks from the factory, in the stage the user chose. */
@Injectable({ providedIn: 'root' })
export class NewTasks {
  private readonly allProjects = inject(ProjectsStore);
  private readonly selection = inject(SelectionStore);
  private readonly store = inject(FactoryStore);
  private readonly toasts = inject(ToastStore);
  private destination: Destination | undefined;
  /** The agent the stage of the task chose. */
  private agent: AgentChoice | undefined;

  /** The projects a task can be created in: the one of the filter, or else all of them. */
  readonly projects = computed(() => {
    const filter = this.store.projectFilter();
    const visible = this.allProjects.visible();
    const chosen = visible.filter((project) => project.id === filter);
    return chosen.length > 0 ? chosen : visible;
  });

  start(projectId: string, stage?: Stage): void {
    const workflowId = this.store.workflow()?.id;
    this.destination = stage && workflowId ? { workflowId, stageId: stage.id } : undefined;
    // Without a stage, the task takes the one of the first workflow for new tasks.
    const first = this.store.workflows()[0];
    this.agent = stageAgent(stage ?? (first && entryStage(first)));
    this.selection.openNewTask(projectId, this.agent);
  }

  /** Shows a task just created, in the stage it was created for. */
  created(entry: FactoryTask): void {
    const destination = this.destination;
    this.destination = undefined;
    // The user may have chosen another agent in the dialog.
    if (this.agent && this.agent.providerIdentifier === entry.task.providerIdentifier) {
      WorkflowsService.StartedAs(entry.task.id, this.agent).catch((error: unknown) =>
        this.toasts.showFailure(error),
      );
    }
    this.agent = undefined;
    if (destination) {
      void this.store.putIn(entry, destination.workflowId, destination.stageId);
    } else {
      this.store.showTask(entry);
    }
  }

  /** Forgets the stage chosen for a task the user gave up creating. */
  forget(): void {
    this.destination = undefined;
    this.agent = undefined;
  }
}

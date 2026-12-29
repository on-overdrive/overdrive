import { inject, Injectable } from '@angular/core';
import type { Project } from '@backend/domain';
import {
  Service as WorkflowsService,
  type AgentChoice,
  type Stage,
} from '@backend/features/workflows';
import type { TrackerIssueSummary } from '@core/integrations/issue-trackers-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { AUTOMATIC_PROJECT, SelectionStore } from '@core/workspace/selection-store';
import { FactoryStore } from './factory-store';
import { ISSUE_TASKS } from './issue-tasks';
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
  private readonly issueTasks = inject(ISSUE_TASKS);
  private destination: Destination | undefined;
  /** The agent the stage of the task chose. */
  private agent: AgentChoice | undefined;

  /** The projects a task can be created in. */
  readonly projects = this.allProjects.visible;

  /** Opens the dialog of a new task, whose project the agent chooses when there are several. */
  startAnywhere(stage?: Stage): void {
    const projects = this.projects();
    this.start(projects.length === 1 ? projects[0].id : AUTOMATIC_PROJECT, stage);
  }

  /** Opens the dialog of a new task. */
  start(projectId: string, stage?: Stage): void {
    this.prepare(stage);
    this.selection.openNewTask(projectId, this.agent);
  }

  /**
   * Starts a task on an issue at once, in the project the agent chooses without
   * one; reports whether it did.
   */
  async startIssue(project: Project | undefined, issue: TrackerIssueSummary): Promise<boolean> {
    this.prepare(this.inputStage());
    let started = false;
    try {
      started = await this.issueTasks.start(project, issue, this.agent);
    } catch (error) {
      this.toasts.showFailure(error);
    }
    if (!started) {
      this.forget();
    }
    return started;
  }

  /**
   * The stage the input of the workflow on screen leads to. None in the first
   * workflow: new tasks go there by themselves, and follow their pull request.
   */
  inputStage(): Stage | undefined {
    const workflow = this.store.workflow();
    const first = workflow?.id === this.store.workflows()[0]?.id;
    return workflow && !first ? entryStage(workflow) : undefined;
  }

  /** Keeps where the next task goes, and the agent of that stage. */
  private prepare(stage?: Stage): void {
    const workflowId = this.store.workflow()?.id;
    this.destination = stage && workflowId ? { workflowId, stageId: stage.id } : undefined;
    // Without a stage, the task takes the one of the first workflow for new tasks.
    const first = this.store.workflows()[0];
    this.agent = stageAgent(stage ?? (first && entryStage(first)));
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

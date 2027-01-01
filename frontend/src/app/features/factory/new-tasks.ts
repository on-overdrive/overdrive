import { inject, Injectable } from '@angular/core';
import type { Project } from '@backend/domain';
import type { AgentChoice, Stage } from '@backend/features/workflows';
import type { TrackerIssueSummary } from '@core/integrations/issue-trackers-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import {
  AUTOMATIC_PROJECT,
  SelectionStore,
  type FactoryPlace,
} from '@core/workspace/selection-store';
import { FactoryStore } from './factory-store';
import { ISSUE_TASKS } from './issue-tasks';
import { entryStage, stageAgent } from './factory-task';

/** Creates tasks from the factory, in the stage the user chose. */
@Injectable({ providedIn: 'root' })
export class NewTasks {
  private readonly allProjects = inject(ProjectsStore);
  private readonly selection = inject(SelectionStore);
  private readonly store = inject(FactoryStore);
  private readonly toasts = inject(ToastStore);
  private readonly issueTasks = inject(ISSUE_TASKS);

  /** The projects a task can be created in. */
  readonly projects = this.allProjects.visible;

  /** Opens the dialog of a new task, whose project the agent chooses when there are several. */
  startAnywhere(stage?: Stage): void {
    const projects = this.projects();
    this.start(projects.length === 1 ? projects[0].id : AUTOMATIC_PROJECT, stage);
  }

  /** Opens the dialog of a new task, for a stage or else for the one of the new tasks. */
  start(projectId: string, stage?: Stage): void {
    const { agent, place } = this.destination(stage);
    this.selection.openNewTask(projectId, agent, place);
  }

  /**
   * Starts a task on an issue at once, in the project the agent chooses without
   * one; reports whether it did.
   */
  async startIssue(project: Project | undefined, issue: TrackerIssueSummary): Promise<boolean> {
    const { agent, place } = this.destination();
    try {
      return await this.issueTasks.start(project, issue, agent, place);
    } catch (error) {
      this.toasts.showFailure(error);
      return false;
    }
  }

  /** Where a task goes in the workflow on screen, and the agent of that stage. */
  private destination(chosen?: Stage): { agent?: AgentChoice; place?: FactoryPlace } {
    const workflow = this.store.workflow();
    const stage = chosen ?? (workflow && entryStage(workflow));
    return {
      agent: stageAgent(stage),
      place: workflow && stage && { workflowId: workflow.id, stageId: stage.id },
    };
  }
}

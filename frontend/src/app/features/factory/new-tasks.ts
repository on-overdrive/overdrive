import { computed, inject, Injectable } from '@angular/core';
import type { Stage } from '@backend/features/workflows';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { FactoryStore } from './factory-store';
import type { FactoryTask } from './factory-task';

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
  private destination: Destination | undefined;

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
    this.selection.openNewTask(projectId);
  }

  /** Shows a task just created, in the stage it was created for. */
  created(entry: FactoryTask): void {
    const destination = this.destination;
    this.destination = undefined;
    if (destination) {
      void this.store.putIn(entry, destination.workflowId, destination.stageId);
    } else {
      this.store.showTask(entry);
    }
  }

  /** Forgets the stage chosen for a task the user gave up creating. */
  forget(): void {
    this.destination = undefined;
  }
}

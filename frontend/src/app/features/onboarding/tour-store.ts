import { Injectable, inject, signal } from '@angular/core';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';

/** The optional tour of the basics: offered after the first setup, and started on demand. */
@Injectable({ providedIn: 'root' })
export class TourStore {
  private readonly panels = inject(PanelsStore);
  private readonly projects = inject(ProjectsStore);
  private readonly tasks = inject(TasksStore);
  private readonly selection = inject(SelectionStore);

  readonly state = signal<'closed' | 'offered' | 'running'>('closed');

  offer(): void {
    this.state.set('offered');
  }

  /** Shows a workspace first, so the tour has its buttons to point at. */
  start(): void {
    this.panels.closeBoard();
    this.panels.closeFactory();
    this.panels.closeReview();
    const firstProject = this.projects.projects()[0];
    const main = firstProject && this.tasks.mainOf(firstProject.id);
    if (!this.tasks.selectedTask() && main) {
      this.selection.select(main.id);
    }
    this.state.set('running');
  }

  close(): void {
    this.state.set('closed');
  }
}

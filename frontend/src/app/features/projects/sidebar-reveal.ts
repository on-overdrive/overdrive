import { afterNextRender, inject, Injectable, Injector } from '@angular/core';
import type { Task } from '@backend/domain';
import { ProjectsStore } from '@core/workspace/projects-store';
import { branchFoldKey, CollapsedProjectsStore } from './collapsed-projects-store';
import { ProjectFilterStore } from './project-filter-store';

/** The row of the task on screen, whatever the view and the width of the sidebar. */
const SELECTED_ROW_SELECTOR = '.sidebar .selected';

/** Shows the selected task in the sidebar, whatever hides it there. */
@Injectable({ providedIn: 'root' })
export class SidebarReveal {
  private readonly projects = inject(ProjectsStore);
  private readonly filters = inject(ProjectFilterStore);
  private readonly collapsed = inject(CollapsedProjectsStore);
  private readonly injector = inject(Injector);

  /** Unfolds what holds the selected task, lifts a filter that hides it, and scrolls to it. */
  reveal(task: Task): void {
    const isProject = ({ id }: { id: string }) => id === task.projectId;
    const project = this.projects.visible().find(isProject);
    if (project && !this.filters.listed().some(isProject)) {
      this.filters.change({ text: '', show: 'all' });
    }
    this.collapsed.expand(task.projectId, project?.groupId ?? '', branchFoldKey(task.branch));
    afterNextRender(
      () => document.querySelector(SELECTED_ROW_SELECTOR)?.scrollIntoView({ block: 'nearest' }),
      { injector: this.injector },
    );
  }
}

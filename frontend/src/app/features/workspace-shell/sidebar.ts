import { Component, inject } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { HiddenProjects } from '@features/projects/hidden-projects';
import { ProjectGroup } from '@features/projects/project-group';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { EmptyState } from '@shared/empty-state';
import { IconButton } from '@shared/icon-button';

/** The left column: every project with its workspaces. */
@Component({
  selector: 'app-sidebar',
  imports: [ProjectGroup, HiddenProjects, EmptyState, IconButton],
  templateUrl: './sidebar.html',
  styleUrl: './sidebar.css',
})
export class Sidebar {
  protected readonly projects = inject(ProjectsStore);
  protected readonly actions = inject(WorkspaceActions);
  private readonly contextMenu = inject(ContextMenuStore);

  protected openAddMenu(event: MouseEvent): void {
    this.contextMenu.openBelow(event, this.actions.addProjectItems());
  }
}

import { Component, computed, inject, input } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { defaultAvatarColor } from '@shared/avatar-colors';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { CollapsedProjectsStore } from './collapsed-projects-store';
import { ProjectGroup } from './project-group';
import type { SidebarEntry } from './sidebar-entries';
import { WorkspaceActions } from './workspace-actions';

/** A group card in the sidebar: its header, then the cards of its projects. */
@Component({
  selector: 'app-project-folder',
  imports: [Icon, IconButton, ProjectGroup],
  templateUrl: './project-folder.html',
  styleUrl: './project-folder.css',
})
export class ProjectFolder {
  readonly entry = input.required<Extract<SidebarEntry, { kind: 'group' }>>();
  private readonly projectsStore = inject(ProjectsStore);
  private readonly collapsedProjects = inject(CollapsedProjectsStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly actions = inject(WorkspaceActions);
  protected readonly group = computed(() => this.entry().group);
  protected readonly color = computed(
    () => this.group().color || defaultAvatarColor(this.group().name),
  );
  protected readonly expanded = computed(() => this.collapsedProjects.isExpanded(this.group().id));

  protected toggleExpanded(): void {
    this.collapsedProjects.toggle(this.group().id);
  }

  protected unpin(): void {
    void this.projectsStore.setGroupPinned(this.group().id, false);
  }

  protected openMenu(event: MouseEvent): void {
    this.contextMenu.openAt(event, this.actions.groupMenuFor(this.group()));
  }
}

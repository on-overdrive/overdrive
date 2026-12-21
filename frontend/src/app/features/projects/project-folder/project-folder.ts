import { Component, computed, inject, input, signal } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { defaultAvatarColor } from '@shared/avatar-colors';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { CollapsedProjectsStore } from '../collapsed-projects-store';
import { ProjectFilterStore } from '../project-filter-store';
import { ProjectGroup } from '../project-group/project-group';
import type { DropZone } from '@core/workspace/sidebar-placement';
import type { SidebarEntry } from '../sidebar-entries';
import { WorkspaceActions } from '../workspace-actions';

/** Share of the header height, at each edge, that drops before or after the group. */
const EDGE_RATIO = 0.25;

/** A group card in the sidebar: its header, then the cards of its projects. */
@Component({
  selector: 'app-project-folder',
  imports: [Icon, IconButton, ProjectGroup, TranslatePipe],
  templateUrl: './project-folder.html',
  styleUrl: './project-folder.css',
  host: {
    '(dragover)': 'dragOverGap($event)',
    '(dragleave)': 'dropZone.set(undefined)',
    '(drop)': 'drop($event)',
    '[class.drop-before]': "dropZone() === 'before'",
    '[class.drop-after]': "dropZone() === 'after'",
    '[class.drop-into]': "dropZone() === 'into'",
    '[class.dragged]': 'projectsStore.dragging() === group().id',
  },
})
export class ProjectFolder {
  readonly entry = input.required<Extract<SidebarEntry, { kind: 'group' }>>();
  protected readonly projectsStore = inject(ProjectsStore);
  private readonly filters = inject(ProjectFilterStore);
  protected readonly dropZone = signal<DropZone | undefined>(undefined);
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

  protected startDrag(event: DragEvent): void {
    event.dataTransfer?.setData('text/plain', this.group().id);
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = 'move';
    }
    this.projectsStore.dragging.set(this.group().id);
  }

  /** The top and bottom quarters of the header drop around the group, the middle into it; a member of the group drops out of it on either half. */
  protected dragOver(event: DragEvent): void {
    const dragged = this.projectsStore.dragging();
    if (!dragged || dragged === this.group().id) {
      return;
    }
    const bounds = (event.currentTarget as HTMLElement).getBoundingClientRect();
    const ratio = (event.clientY - bounds.top) / bounds.height;
    const ownMember = this.projectsStore
      .projects()
      .some((project) => project.id === dragged && project.groupId === this.group().id);
    const edge = ownMember ? 0.5 : EDGE_RATIO;
    const zone = ratio < edge ? 'before' : ratio > 1 - edge ? 'after' : 'into';
    if (zone === 'into' && this.projectsStore.findGroup(dragged)) {
      this.dropZone.set(undefined);
      return;
    }
    event.preventDefault();
    this.dropZone.set(zone);
  }

  /** The message of an empty group drops into it. */
  protected dragOverEmpty(event: DragEvent): void {
    const dragged = this.projectsStore.dragging();
    if (!dragged || this.projectsStore.findGroup(dragged)) {
      return;
    }
    event.preventDefault();
    this.dropZone.set('into');
  }

  /** The gap below the card drops after the group. */
  protected dragOverGap(event: DragEvent): void {
    const dragged = this.projectsStore.dragging();
    if (event.target !== event.currentTarget || !dragged || dragged === this.group().id) {
      return;
    }
    event.preventDefault();
    this.dropZone.set('after');
  }

  protected drop(event: DragEvent): void {
    const dragged = this.projectsStore.dragging();
    const zone = this.dropZone();
    this.dropZone.set(undefined);
    this.projectsStore.dragging.set(undefined);
    if (!dragged || !zone) {
      return;
    }
    event.preventDefault();
    void this.filters.place(dragged, this.group().id, zone);
  }

  protected openMenu(event: MouseEvent): void {
    this.contextMenu.openAt(event, this.actions.groupMenuFor(this.group()));
  }
}

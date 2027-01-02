import { Component, computed, inject, signal } from '@angular/core';
import { TaskStatus } from '@backend/domain';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { BotsStore } from '@core/workspace/bots-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore, type SidebarView } from '@core/workspace/selection-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { BranchGroupsView } from '@features/branch-groups/branch-groups-view/branch-groups-view';
import { BotList } from '@features/bots/bot-list/bot-list';
import { HiddenProjects } from '@features/projects/hidden-projects/hidden-projects';
import { ProjectFilterBar } from '@features/projects/project-filter-bar/project-filter-bar';
import { ProjectFilterStore } from '@features/projects/project-filter-store';
import { ProjectFolder } from '@features/projects/project-folder/project-folder';
import { ProjectGroup } from '@features/projects/project-group/project-group';
import type { SidebarEntry } from '@features/projects/sidebar-entries';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { EmptyState } from '@shared/empty-state/empty-state';
import { IconButton } from '@shared/icon-button/icon-button';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { injectSidebarView } from '../sidebar-view';

const VIEW_OPTIONS: SegmentOption<SidebarView>[] = [
  { value: 'projects', label: 'Projects', icon: 'folder', command: 'sidebar.projects' },
  { value: 'branches', label: 'Branches', icon: 'branch', command: 'sidebar.branches' },
  { value: 'bots', label: 'Bots', icon: 'bot', command: 'sidebar.bots' },
];

/** What a bot calls the user for, in words. */
const CALL_LABELS: Partial<Record<TaskStatus, string>> = {
  [TaskStatus.TaskStatusWaitingForInput]: 'Waiting for you',
  [TaskStatus.TaskStatusFailed]: 'Something went wrong',
  [TaskStatus.TaskStatusCompleted]: 'Finished',
};

/**
 * The left column: every project with its workspaces, or every branch with
 * its workspace in each project.
 */
@Component({
  selector: 'app-sidebar',
  imports: [
    TranslatePipe,
    ProjectGroup,
    ProjectFolder,
    ProjectFilterBar,
    HiddenProjects,
    EmptyState,
    IconButton,
    SegmentedControl,
    BranchGroupsView,
    BotList,
  ],
  templateUrl: './sidebar.html',
  styleUrl: './sidebar.css',
})
export class Sidebar {
  protected readonly panels = inject(PanelsStore);
  protected readonly projects = inject(ProjectsStore);
  protected readonly filters = inject(ProjectFilterStore);
  protected readonly actions = inject(WorkspaceActions);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly selection = inject(SelectionStore);
  private readonly bots = inject(BotsStore);
  protected readonly view = injectSidebarView();
  /** The bots tab tells, from the other views, that a bot calls the user. */
  protected readonly viewOptions = computed(() => {
    if (!this.bots.enabled()) {
      return VIEW_OPTIONS.filter((option) => option.value !== 'bots');
    }
    const call = this.view() === 'bots' ? undefined : this.bots.call();
    return VIEW_OPTIONS.map((option) =>
      option.value === 'bots' && call
        ? { ...option, dot: { status: call, label: CALL_LABELS[call] ?? '' } }
        : option,
    );
  });

  protected readonly endDrop = signal(false);

  /** The empty space below the last entry drops last at the top level, out of any group. */
  protected dragOverEnd(event: DragEvent): void {
    const list = event.currentTarget as HTMLElement;
    const lastEntry = [
      ...list.querySelectorAll(':scope > app-project-folder, :scope > app-project-group'),
    ].at(-1);
    const onEmptySpace =
      event.target === list &&
      (!lastEntry || event.clientY > lastEntry.getBoundingClientRect().bottom);
    const accepted = onEmptySpace && !!this.projects.dragging();
    this.endDrop.set(accepted);
    if (accepted) {
      event.preventDefault();
    }
  }

  protected dropOnEnd(event: DragEvent): void {
    const dragged = this.projects.dragging();
    if (!this.endDrop() || !dragged) {
      return;
    }
    event.preventDefault();
    this.endDrop.set(false);
    this.projects.dragging.set(undefined);
    void this.filters.place(dragged, '', 'after');
  }

  protected entryKey(entry: SidebarEntry): string {
    return entry.kind === 'group' ? entry.group.id : entry.project.id;
  }

  /** The plus of the header adds what the view lists: a project, or a bot. */
  protected add(event: MouseEvent): void {
    if (this.view() === 'bots') {
      this.selection.botIdForEditing.set('');
      return;
    }
    this.openAddMenu(event);
  }

  protected openAddMenu(event: MouseEvent): void {
    this.contextMenu.openBelow(event, this.actions.addProjectItems());
  }

  protected changeView(view: SidebarView): void {
    this.selection.changeSidebarView(view);
  }
}

import { Component, computed, inject, signal } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { BotsStore } from '@core/workspace/bots-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { BranchGroupsView } from '@features/branch-groups/branch-groups-view';
import { BotList } from '@features/bots/bot-list';
import { HiddenProjects } from '@features/projects/hidden-projects';
import { ProjectFilterBar } from '@features/projects/project-filter-bar';
import { ProjectFilterStore } from '@features/projects/project-filter-store';
import { ProjectFolder } from '@features/projects/project-folder';
import { ProjectGroup } from '@features/projects/project-group';
import type { SidebarEntry } from '@features/projects/sidebar-entries';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { EmptyState } from '@shared/empty-state';
import { IconButton } from '@shared/icon-button';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

type SidebarView = 'projects' | 'branches' | 'bots';

const VIEW_OPTIONS: SegmentOption<SidebarView>[] = [
  { value: 'projects', label: 'Projects', icon: 'folder' },
  { value: 'branches', label: 'Branches', icon: 'branch' },
  { value: 'bots', label: 'Bots', icon: 'bot' },
];
const VIEW_STORAGE_KEY = 'overdrive.sidebar-view';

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
  protected readonly viewOptions = computed(() =>
    this.bots.enabled() ? VIEW_OPTIONS : VIEW_OPTIONS.filter((option) => option.value !== 'bots'),
  );
  private readonly chosenView = signal<SidebarView>(readView());
  /** The view shown: the bots fall back to the projects while they are off. */
  protected readonly view = computed<SidebarView>(() =>
    this.chosenView() === 'bots' && !this.bots.enabled() ? 'projects' : this.chosenView(),
  );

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
    const accepted = onEmptySpace && this.filters.reorderable() && !!this.projects.dragging();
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
    void this.projects.place(dragged, '', 'after');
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
    this.chosenView.set(view);
    try {
      localStorage.setItem(VIEW_STORAGE_KEY, view);
    } catch {
      // The choice applies to this session only.
    }
  }
}

function readView(): SidebarView {
  try {
    const saved = localStorage.getItem(VIEW_STORAGE_KEY);
    return saved === 'branches' || saved === 'bots' ? saved : 'projects';
  } catch {
    return 'projects';
  }
}

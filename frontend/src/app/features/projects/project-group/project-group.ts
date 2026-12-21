import { Component, computed, inject, input, signal } from '@angular/core';
import { TaskKind, type Project, type Task } from '@backend/domain';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { MainWorkspaceItem } from '@features/tasks/main-workspace-item/main-workspace-item';
import { TaskListItem } from '@features/tasks/task-list-item/task-list-item';
import { BackgroundShellsStore } from '@core/workspace/background-shells-store';
import { BranchOpener } from '../branch-opener';
import { CollapsedProjectsStore } from '../collapsed-projects-store';
import { ProjectHeader } from '../project-header/project-header';
import { WorkspaceActions } from '../workspace-actions';
import { WorktreeReorder } from '../worktree-reorder';

/**
 * A project card in the sidebar: its header, its main branch first, its
 * worktrees below. A right click opens the project menu.
 */
import { ProjectFilterStore } from '../project-filter-store';

@Component({
  selector: 'app-project-group',
  imports: [ProjectHeader, MainWorkspaceItem, TaskListItem, WorktreeReorder],
  templateUrl: './project-group.html',
  styleUrl: './project-group.css',
  host: {
    '(contextmenu)': 'openMenu($event)',
    '(dragover)': 'dragOver($event)',
    '(dragleave)': 'dropPlacement.set(undefined)',
    '(drop)': 'drop($event)',
    '[class.drop-before]': "dropPlacement() === 'before'",
    '[class.drop-after]': "dropPlacement() === 'after'",
    '[class.dragged]': 'projects.dragging() === project().id',
  },
})
export class ProjectGroup {
  readonly project = input.required<Project>();
  protected readonly selection = inject(SelectionStore);
  protected readonly actions = inject(WorkspaceActions);
  protected readonly branches = inject(BranchOpener);
  private readonly tasksStore = inject(TasksStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly toasts = inject(ToastStore);
  private readonly collapsedProjects = inject(CollapsedProjectsStore);
  /** Whether the worktrees of the project show; the choice outlives the session. */
  protected readonly expanded = computed(() =>
    this.collapsedProjects.isExpanded(this.project().id),
  );
  protected readonly projects = inject(ProjectsStore);
  private readonly filters = inject(ProjectFilterStore);
  protected readonly dropPlacement = signal<'before' | 'after' | undefined>(undefined);

  private readonly backgroundShells = inject(BackgroundShellsStore);
  /** The background commands of every task of the project. */
  protected readonly shells = computed(() =>
    this.tasksStore
      .tasks()
      .filter((task) => task.projectId === this.project().id)
      .flatMap((task) => this.backgroundShells.ofTask(task.id)),
  );
  protected readonly main = computed(() => this.tasksStore.mainOf(this.project().id));
  protected readonly worktrees = computed(() =>
    this.tasksStore
      .tasks()
      .filter(
        (task) => task.projectId === this.project().id && task.kind !== TaskKind.TaskKindMain,
      ),
  );

  protected toggleExpanded(): void {
    this.collapsedProjects.toggle(this.project().id);
  }

  protected openMenu(event: MouseEvent, task?: Task): void {
    this.contextMenu.openAt(event, this.actions.menuFor(this.project(), task));
  }

  protected async rename(taskId: string, title: string): Promise<void> {
    try {
      await this.tasksStore.rename(taskId, title);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected startDrag(event: DragEvent): void {
    event.dataTransfer?.setData('text/plain', this.project().id);
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = 'move';
    }
    this.projects.dragging.set(this.project().id);
  }

  protected dragOver(event: DragEvent): void {
    const dragged = this.projects.dragging();
    if (!dragged || dragged === this.project().id || dragged === this.project().groupId) {
      return;
    }
    event.preventDefault();
    const bounds = (event.currentTarget as HTMLElement).getBoundingClientRect();
    this.dropPlacement.set(event.clientY > bounds.top + bounds.height / 2 ? 'after' : 'before');
  }

  protected drop(event: DragEvent): void {
    const dragged = this.projects.dragging();
    const placement = this.dropPlacement();
    this.dropPlacement.set(undefined);
    this.projects.dragging.set(undefined);
    if (
      !dragged ||
      !placement ||
      dragged === this.project().id ||
      dragged === this.project().groupId
    ) {
      return;
    }
    event.preventDefault();
    void this.filters.place(dragged, this.project().id, placement);
  }
}

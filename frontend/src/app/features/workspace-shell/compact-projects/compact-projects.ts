import { Component, computed, inject, signal } from '@angular/core';
import { TaskKind, TaskStatus, type Project, type ProjectGroup, type Task } from '@backend/domain';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { ProjectFilterStore } from '@features/projects/project-filter-store';
import { BranchOpener } from '@features/projects/branch-opener';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { WorktreeReorder } from '@features/projects/worktree-reorder';
import { MainWorkspaceItem } from '@features/tasks/main-workspace-item/main-workspace-item';
import { TaskListItem } from '@features/tasks/task-list-item/task-list-item';
import { taskStatusLabel } from '@features/tasks/task-status-label';
import { defaultAvatarColor } from '@shared/avatar-colors';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import { StatusDot } from '@shared/status-dot/status-dot';

/** How long the card stays once the pointer leaves, in milliseconds. */
const CLOSE_DELAY = 180;
/** Room kept between the card and the window's edges, in pixels. */
const MARGIN = 8;
/** The card moves up rather than show less than this, in pixels. */
const MINIMUM_CARD_HEIGHT = 160;

interface CompactRow {
  id: string;
  group?: ProjectGroup;
  color: string;
  members: CompactProject[];
}

interface CompactProject {
  project: Project;
  main: Task | undefined;
  worktrees: Task[];
}

/**
 * The projects in the compact sidebar: each project's avatar opens its main
 * branch, and a tile under it stands for each of its worktrees.
 */
@Component({
  selector: 'app-compact-projects',
  imports: [
    TranslatePipe,
    IconButton,
    ProjectAvatar,
    StatusDot,
    MainWorkspaceItem,
    TaskListItem,
    WorktreeReorder,
  ],
  host: { '(keydown.escape)': 'closePeek()' },
  templateUrl: './compact-projects.html',
  styleUrls: ['../compact-column.css', './compact-projects.css'],
})
export class CompactProjects {
  protected readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);
  private readonly filters = inject(ProjectFilterStore);
  private readonly actions = inject(WorkspaceActions);
  private readonly branches = inject(BranchOpener);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly i18n = inject(I18nStore);
  protected readonly idle = TaskStatus.TaskStatusIdle;

  protected readonly rows = computed<CompactRow[]>(() =>
    this.filters.entries().map((entry) =>
      entry.kind === 'group'
        ? {
            id: entry.group.id,
            group: entry.group,
            color: entry.group.color || defaultAvatarColor(entry.group.name),
            members: entry.projects.map((project) => this.compactProject(project)),
          }
        : { id: entry.project.id, color: '', members: [this.compactProject(entry.project)] },
    ),
  );

  private readonly entries = computed(() => this.rows().flatMap((row) => row.members));

  private compactProject(project: Project): CompactProject {
    return {
      project,
      main: this.tasks.mainOf(project.id),
      worktrees: this.tasks
        .tasks()
        .filter((task) => task.projectId === project.id && task.kind !== TaskKind.TaskKindMain),
    };
  }

  private readonly toasts = inject(ToastStore);
  private readonly peekedProject = signal<{ id: string; top: number; left: number } | undefined>(
    undefined,
  );
  private closeTimer: ReturnType<typeof setTimeout> | undefined;

  /** The project whose workspaces show on the card, where it shows. */
  protected readonly peeked = computed(() => {
    const peeked = this.peekedProject();
    const entry = this.entries().find((candidate) => candidate.project.id === peeked?.id);
    if (!peeked || !entry) {
      return undefined;
    }
    const top = Math.max(MARGIN, Math.min(peeked.top, window.innerHeight - MINIMUM_CARD_HEIGHT));
    return { entry, top, left: peeked.left, maximumHeight: window.innerHeight - top - MARGIN };
  });

  /** Shows the card of a project beside its section of the column. */
  protected peek(projectId: string, event: Event): void {
    this.cancelPeekClose();
    const section = event.currentTarget as HTMLElement;
    const bounds = section.getBoundingClientRect();
    const column = (section.closest('nav') ?? section).getBoundingClientRect();
    this.peekedProject.set({ id: projectId, top: bounds.top - 8, left: column.right + 6 });
  }

  /** Leaves time to move the pointer from the column to the card. */
  protected schedulePeekClose(): void {
    this.cancelPeekClose();
    this.closeTimer = setTimeout(() => this.peekedProject.set(undefined), CLOSE_DELAY);
  }

  protected cancelPeekClose(): void {
    clearTimeout(this.closeTimer);
  }

  protected closePeek(): void {
    this.cancelPeekClose();
    this.peekedProject.set(undefined);
  }

  protected choose(taskId: string): void {
    this.selection.select(taskId);
    this.closePeek();
  }

  protected chooseMain(main: Task): void {
    void this.branches.open(main);
    this.closePeek();
  }

  protected newTask(project: Project): void {
    this.closePeek();
    this.actions.newTask(project);
  }

  protected async rename(taskId: string, title: string): Promise<void> {
    try {
      await this.tasks.rename(taskId, title);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected openMain(entry: CompactProject): void {
    if (entry.main) {
      void this.branches.open(entry.main);
    }
  }

  protected openMenu(event: MouseEvent, project: Project, task?: Task): void {
    this.contextMenu.openAt(event, this.actions.menuFor(project, task));
  }

  protected statusLabel(task: Task): string {
    return taskStatusLabel(task.status);
  }

  protected needsAttention(task: Task): boolean {
    return [TaskStatus.TaskStatusWaitingForInput, TaskStatus.TaskStatusCompleted].includes(
      task.status,
    );
  }

  protected describe(task: Task): string {
    const status = this.statusLabel(task);
    return status ? `${task.title} · ${this.i18n.t(status)}` : task.title;
  }

  /** The first letters of the title's first two words: "fix login redirect" is "FL". */
  protected initials(title: string): string {
    const words = title.split(/[\s\-_/.]+/).filter((word) => /[\p{L}\p{N}]/u.test(word));
    const letters = words.slice(0, 2).map((word) => [...word][0]);
    return (letters.join('') || '·').toUpperCase();
  }
}

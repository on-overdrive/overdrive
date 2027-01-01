import { Component, computed, inject } from '@angular/core';
import { TaskKind, TaskStatus, type Project, type Task } from '@backend/domain';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { ProjectFilterStore } from '@features/projects/project-filter-store';
import { BranchOpener } from '@features/projects/branch-opener';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { taskStatusLabel } from '@features/tasks/task-status-label';
import { defaultAvatarColor } from '@shared/avatar-colors';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import { StatusDot } from '@shared/status-dot/status-dot';
import {
  CompactProjectCard,
  type WorkspaceMenuRequest,
} from '../compact-project-card/compact-project-card';
import type { CompactProject, CompactRow } from '../compact-project';
import { ProjectPeek } from '../project-peek';

/**
 * The projects in the compact sidebar: each project's avatar opens its main
 * branch, and a tile under it stands for each of its worktrees.
 */
@Component({
  selector: 'app-compact-projects',
  imports: [TranslatePipe, ProjectAvatar, StatusDot, CompactProjectCard],
  host: { '(keydown.escape)': 'peek.close()' },
  templateUrl: './compact-projects.html',
  styleUrl: '../compact-column.css',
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

  /** The card of the project the pointer or the focus is on. */
  protected readonly peek = new ProjectPeek(this.entries);

  protected choose(taskId: string): void {
    this.selection.select(taskId);
    this.peek.close();
  }

  protected chooseMain(main: Task): void {
    void this.branches.open(main);
    this.peek.close();
  }

  protected newTask(project: Project): void {
    this.peek.close();
    this.actions.newTask(project);
  }

  protected openMain(entry: CompactProject): void {
    if (entry.main) {
      void this.branches.open(entry.main);
    }
  }

  protected openCardMenu({ event, project, task }: WorkspaceMenuRequest): void {
    this.openMenu(event, project, task);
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

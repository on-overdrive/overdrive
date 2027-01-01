import { Component, computed, effect, inject, signal, untracked } from '@angular/core';
import { Service as SourceControlService, type Commit } from '@backend/features/sourcecontrol';
import { readFailure } from '@core/runtime/failure';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { FetchStore } from '@core/workspace/fetch-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { EmptyState } from '@shared/empty-state/empty-state';
import { IconButton } from '@shared/icon-button/icon-button';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { layOutGraph, type GraphRow } from '../commit-graph';
import { CommitDetails } from '../commit-details/commit-details';
import { CommitMenu } from '../commit-menu';
import { CommitRow } from '../commit-row/commit-row';

type HistoryScope = 'branch' | 'all';

const SCOPE_OPTIONS: SegmentOption<HistoryScope>[] = [
  { value: 'branch', label: 'This branch' },
  { value: 'all', label: 'All branches' },
];
/** Lanes beyond this squeeze into the last one, to leave room for subjects. */
const MAXIMUM_VISIBLE_LANES = 8;

/** The history of the task's branch, drawn as a graph with its base branch. */
@Component({
  selector: 'app-history-panel',
  imports: [CommitRow, CommitDetails, EmptyState, IconButton, SegmentedControl],
  templateUrl: './history-panel.html',
  styleUrl: './history-panel.css',
})
export class HistoryPanel {
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  private readonly changes = inject(WorktreeChangesStore);
  private readonly fetches = inject(FetchStore);
  private readonly commitMenu = inject(CommitMenu);

  protected readonly scopeOptions = SCOPE_OPTIONS;
  protected readonly scope = signal<HistoryScope>('branch');
  protected readonly commits = signal<Commit[]>([]);
  protected readonly failure = signal('');
  protected readonly expandedHash = signal('');
  protected readonly worktreePath = computed(() => this.tasks.selectedTask()?.worktreePath ?? '');
  protected readonly rows = computed(() =>
    layOutGraph(this.commits()).map((row) => ({
      ...row,
      lane: Math.min(row.lane, MAXIMUM_VISIBLE_LANES - 1),
      edges: row.edges.map((edge) => ({
        ...edge,
        from: Math.min(edge.from, MAXIMUM_VISIBLE_LANES - 1),
        to: Math.min(edge.to, MAXIMUM_VISIBLE_LANES - 1),
      })),
    })),
  );
  protected readonly lanes = computed(() =>
    Math.min(MAXIMUM_VISIBLE_LANES, Math.max(1, ...this.rows().map((row) => row.width))),
  );

  constructor() {
    effect(() => {
      this.tasks.selectedTask();
      this.scope();
      // A commit empties the staged changes: the history moved.
      this.changes.staged();
      // A fetch or a pull moves the remote branches.
      this.fetches.generation();
      untracked(() => void this.reload());
    });
  }

  protected toggle(hash: string): void {
    this.expandedHash.update((expanded) => (expanded === hash ? '' : hash));
  }

  protected openMenu(event: MouseEvent, commit: Commit): void {
    this.commitMenu.open(event, commit, this.worktreePath(), () => void this.reload());
  }

  /** Lanes whose line goes on below the row, past an expanded card. */
  protected continuingLanes(row: GraphRow): number[] {
    const lanes = row.edges.filter((edge) => edge.kind !== 'in').map((edge) => edge.to);
    return [...new Set(lanes)];
  }

  protected async reload(): Promise<void> {
    const task = this.tasks.selectedTask();
    const project = task ? this.projects.find(task.projectId) : undefined;
    if (!inDesktopHost() || !task?.worktreePath || !project) {
      this.commits.set([]);
      return;
    }
    try {
      const commits = await SourceControlService.History({
        worktreePath: task.worktreePath,
        baseBranch: project.baseBranch,
        allBranches: this.scope() === 'all',
        limit: 0,
      });
      this.commits.set(commits ?? []);
      this.failure.set('');
    } catch (error) {
      this.failure.set(readFailure(error).message);
    }
  }
}

import { Component, computed, effect, inject, signal } from '@angular/core';
import { PanelsStore } from '@core/workspace/panels-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { ChangeFolder } from '@shared/diff/change-folder/change-folder';
import { changeRows } from '@shared/diff/change-tree';
import { ChangeTreePreference, toggledFolder } from '@shared/diff/change-tree-preference';
import { DiffFile } from '@shared/diff/diff-file/diff-file';
import type { ImageLoader } from '@shared/diff/image-preview';
import { HiddenSubmodulesNote } from '@shared/diff/hidden-submodules-note/hidden-submodules-note';
import { EmptyState } from '@shared/empty-state/empty-state';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { ComparisonBase } from '../comparison-base/comparison-base';
import { DiffSummary } from '../diff-summary/diff-summary';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ShortcutPopupTrigger } from '@shared/shortcut-popup-trigger';

/** Files this collapses by default, to keep long reviews readable. */
const COLLAPSE_ABOVE_FILE_COUNT = 12;
/** Files above which a filter helps find one. */
const FILTER_ABOVE_FILE_COUNT = 8;

/** Every change of the task since it left a base branch, for review. */
@Component({
  selector: 'app-diff-panel',
  imports: [
    TranslatePipe,
    ChangeFolder,
    ComparisonBase,
    DiffFile,
    DiffSummary,
    EmptyState,
    HiddenSubmodulesNote,
    Icon,
    IconButton,
    ShortcutPopupTrigger,
  ],
  templateUrl: './diff-panel.html',
  styleUrl: './diff-panel.css',
})
export class DiffPanel {
  protected readonly changes = inject(WorktreeChangesStore);
  private readonly tasks = inject(TasksStore);
  protected readonly panels = inject(PanelsStore);
  protected readonly filterThreshold = FILTER_ABOVE_FILE_COUNT;
  protected readonly filter = signal('');
  protected readonly imageLoader: ImageLoader = (change) =>
    this.changes.imageVersionsAgainstBase(change);
  /** The user's choice; until then, small reviews open and long ones stay closed. */
  private readonly expandedByUser = signal<boolean | undefined>(undefined);
  /** Changes when the user expands or collapses all, resetting each file. */
  protected readonly generation = signal(0);

  /**
   * Whether the files open at first, chosen once per task and base from
   * how many changed: a long review starts closed, and stays so as the agent adds
   * files, rather than closing everything at once on the way.
   */
  private readonly expandedAtFirst = signal<boolean | undefined>(undefined);
  protected readonly allExpanded = computed(
    () => this.expandedByUser() ?? this.expandedAtFirst() ?? true,
  );
  private readonly treePreference = inject(ChangeTreePreference);
  protected readonly tree = this.treePreference.tree;
  protected readonly collapsedFolders = signal<ReadonlySet<string>>(new Set());
  protected readonly rows = computed(() =>
    changeRows(this.visibleChanges(), this.filter() ? new Set() : this.collapsedFolders()),
  );
  protected readonly visibleChanges = computed(() => {
    const filter = this.filter().trim().toLowerCase();
    const changes = this.changes.againstBase();
    return filter
      ? changes.filter((change) => change.path.toLowerCase().includes(filter))
      : changes;
  });

  constructor() {
    let taskId: string | undefined;
    let baseBranch: string | undefined;
    effect(() => {
      const task = this.tasks.selectedTask();
      const base = this.changes.baseBranch();
      const count = this.changes.againstBase().length;
      if (task?.id !== taskId || base !== baseBranch) {
        taskId = task?.id;
        baseBranch = base;
        this.expandedAtFirst.set(undefined);
        this.expandedByUser.set(undefined);
        this.collapsedFolders.set(new Set());
      }
      if (this.expandedAtFirst() === undefined && count > 0) {
        this.expandedAtFirst.set(count <= COLLAPSE_ABOVE_FILE_COUNT);
      }
    });
  }

  /** Every folder of the tree, open or not. */
  protected readonly folderPaths = computed(() =>
    changeRows(this.visibleChanges(), new Set()).flatMap((row) =>
      row.kind === 'folder' ? [row.path] : [],
    ),
  );
  protected readonly allFoldersCollapsed = computed(() => {
    const collapsed = this.collapsedFolders();
    return this.folderPaths().every((path) => collapsed.has(path));
  });

  protected toggleAllFolders(): void {
    this.collapsedFolders.set(this.allFoldersCollapsed() ? new Set() : new Set(this.folderPaths()));
  }

  protected toggleTree(): void {
    this.treePreference.toggle();
  }

  protected toggleFolder(path: string): void {
    this.collapsedFolders.set(toggledFolder(this.collapsedFolders(), path));
  }

  protected toggleAll(): void {
    this.expandedByUser.set(!this.allExpanded());
    this.generation.update((generation) => generation + 1);
  }
}

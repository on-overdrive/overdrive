import { NgTemplateOutlet } from '@angular/common';
import { Component, computed, effect, inject, input, signal } from '@angular/core';
import type { FileChange } from '@backend/domain';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { ChangeFolder } from '@shared/diff/change-folder/change-folder';
import { changeRows } from '@shared/diff/change-tree';
import { ChangeTreePreference, toggledFolder } from '@shared/diff/change-tree-preference';
import { DiffFile } from '@shared/diff/diff-file/diff-file';
import type { ImageLoader } from '@shared/diff/image-preview';
import type { HunkActionKind } from '@shared/diff/hunk-action';
import { IconButton } from '@shared/icon-button/icon-button';
import { SourceControlActions } from '../source-control-actions';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The staged or the unstaged changes, with folder, file and hunk actions. */
@Component({
  selector: 'app-change-group',
  imports: [TranslatePipe, ChangeFolder, DiffFile, IconButton, NgTemplateOutlet],
  templateUrl: './change-group.html',
  styleUrl: './change-group.css',
})
export class ChangeGroup {
  readonly title = input.required<string>();
  readonly changes = input.required<FileChange[]>();
  readonly staged = input.required<boolean>();
  protected readonly actions = inject(SourceControlActions);
  private readonly worktreeChanges = inject(WorktreeChangesStore);
  protected readonly imageLoader = computed<ImageLoader>(() => {
    const staged = this.staged();
    return (change) => this.worktreeChanges.imageVersions(change, staged);
  });
  protected readonly paths = computed(() => this.changes().map((change) => change.path));
  protected readonly hunkActions = computed<HunkActionKind[]>(() =>
    this.staged() ? ['unstage'] : ['stage', 'discard'],
  );

  protected readonly treePreference = inject(ChangeTreePreference);
  protected readonly tree = this.treePreference.tree;
  protected readonly collapsedFolders = signal<ReadonlySet<string>>(new Set());
  protected readonly rows = computed(() => changeRows(this.changes(), this.collapsedFolders()));
  /** Every folder of the tree, open or not. */
  protected readonly folderPaths = computed(() =>
    changeRows(this.changes(), new Set()).flatMap((row) =>
      row.kind === 'folder' ? [row.path] : [],
    ),
  );
  protected readonly allFoldersCollapsed = computed(() => {
    const collapsed = this.collapsedFolders();
    return this.folderPaths().every((path) => collapsed.has(path));
  });

  constructor() {
    // The folders of another task open again.
    const tasks = inject(TasksStore);
    const taskId = computed(() => tasks.selectedTask()?.id);
    effect(() => {
      taskId();
      this.collapsedFolders.set(new Set());
    });
  }

  /** The changed files of a folder and of those within it. */
  protected pathsWithin(folder: string): string[] {
    return this.paths().filter((path) => path.startsWith(`${folder}/`));
  }

  protected toggleFolder(path: string): void {
    this.collapsedFolders.set(toggledFolder(this.collapsedFolders(), path));
  }

  protected toggleAllFolders(): void {
    this.collapsedFolders.set(this.allFoldersCollapsed() ? new Set() : new Set(this.folderPaths()));
  }
}

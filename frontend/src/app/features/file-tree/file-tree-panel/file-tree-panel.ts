import { Component, effect, inject, untracked } from '@angular/core';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { ChangeFolder } from '@shared/diff/change-folder/change-folder';
import { STATUS_LETTERS } from '@shared/diff/diff-file/diff-file';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { FileTreeStore } from '../file-tree-store';

/** The files of the worktree as a tree; a click opens one in a central tab. */
@Component({
  selector: 'app-file-tree-panel',
  imports: [TranslatePipe, ChangeFolder, Icon],
  templateUrl: './file-tree-panel.html',
  styleUrl: './file-tree-panel.css',
})
export class FileTreePanel {
  protected readonly tree = inject(FileTreeStore);
  protected readonly letters = STATUS_LETTERS;
  private readonly tasks = inject(TasksStore);
  private readonly changes = inject(WorktreeChangesStore);
  private readonly layouts = inject(LayoutsStore);

  constructor() {
    // The changes are watched: when they move, files may have come or gone.
    effect(() => {
      const taskId = this.tasks.selectedTask()?.id;
      this.changes.againstBase();
      if (taskId) {
        untracked(() => void this.tree.load(taskId));
      }
    });
  }

  protected open(path: string): void {
    const taskId = this.tasks.selectedTask()?.id;
    if (taskId) {
      void this.layouts.openFileTab(taskId, path, 1);
    }
  }
}

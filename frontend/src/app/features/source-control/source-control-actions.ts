import { inject, Injectable } from '@angular/core';
import { Service as SourceControlService } from '@backend/features/sourcecontrol';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import type { HunkAction } from '@shared/diff/hunk-action';

/** Stages, discards, commits and pushes the changes of the task on screen. */
@Injectable({ providedIn: 'root' })
export class SourceControlActions {
  private readonly tasks = inject(TasksStore);
  private readonly changes = inject(WorktreeChangesStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly reviews = inject(ReviewsStore);

  async stageFiles(paths: string[]): Promise<void> {
    await this.run((worktree) => SourceControlService.StageFiles(worktree, paths));
  }

  async unstageFiles(paths: string[]): Promise<void> {
    await this.run((worktree) => SourceControlService.UnstageFiles(worktree, paths));
  }

  async discardFiles(paths: string[]): Promise<void> {
    const confirmed = await this.confirmations.ask({
      title:
        paths.length === 1
          ? `Discard the changes of ${paths[0]}?`
          : `Discard the changes of ${paths.length} files?`,
      message: 'Unstaged changes are lost and new files are deleted. This cannot be undone.',
      confirmLabel: 'Discard',
      tone: 'danger',
    });
    if (confirmed) {
      await this.run((worktree) => SourceControlService.DiscardFiles(worktree, paths));
    }
  }

  async applyHunk(action: HunkAction): Promise<void> {
    if (action.kind === 'discard') {
      const confirmed = await this.confirmations.ask({
        title: 'Discard this hunk?',
        message: `The change in ${action.path} is lost. This cannot be undone.`,
        confirmLabel: 'Discard',
        tone: 'danger',
      });
      if (!confirmed) {
        return;
      }
    }
    await this.run((worktreePath) => {
      const request = { worktreePath, path: action.path, hunk: action.hunk };
      switch (action.kind) {
        case 'stage':
          return SourceControlService.StageHunk(request);
        case 'unstage':
          return SourceControlService.UnstageHunk(request);
        case 'discard':
          return SourceControlService.DiscardHunk(request);
      }
    });
  }

  async commit(message: string): Promise<boolean> {
    return this.run(async (worktree) => {
      const hash = await SourceControlService.Commit(worktree, message);
      this.toasts.show(`Committed ${hash.slice(0, 7)}`, 'success');
    });
  }

  /** Pushes the branch, then reads its pull request and builds again. */
  async push(): Promise<boolean> {
    const task = this.tasks.selectedTask();
    const pushed = await this.run(async (worktree) => {
      await SourceControlService.Push(worktree);
      this.toasts.show('Pushed', 'success');
    });
    if (pushed && task) {
      void this.reviews.load(task);
    }
    return pushed;
  }

  private async run(operation: (worktreePath: string) => Promise<unknown>): Promise<boolean> {
    const worktreePath = this.tasks.selectedTask()?.worktreePath;
    if (!worktreePath) {
      return false;
    }
    try {
      await operation(worktreePath);
      return true;
    } catch (error) {
      this.toasts.showFailure(error);
      return false;
    } finally {
      await this.changes.refresh();
    }
  }
}

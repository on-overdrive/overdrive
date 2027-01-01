import { inject, Injectable } from '@angular/core';
import { Service as SourceControlService } from '@backend/features/sourcecontrol';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { WithoutHooks } from '@core/dialogs/without-hooks';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { readFailure } from '@core/runtime/failure';
import { FetchStore } from '@core/workspace/fetch-store';
import { ToastStore } from '@core/notifications/toast-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import type { HunkAction } from '@shared/diff/hunk-action';
import { I18nStore } from '@shared/i18n/i18n-store';

/** Stages, discards, commits, pushes and pulls the changes of the task on screen. */
@Injectable({ providedIn: 'root' })
export class SourceControlActions {
  private readonly tasks = inject(TasksStore);
  private readonly changes = inject(WorktreeChangesStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly reviews = inject(ReviewsStore);
  private readonly fetches = inject(FetchStore);
  private readonly i18n = inject(I18nStore);
  private readonly withoutHooks = inject(WithoutHooks);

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
          ? this.i18n.t('Discard the changes of {path}?', { path: paths[0] })
          : this.i18n.t('Discard the changes of {count} files?', { count: paths.length }),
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
        message: this.i18n.t('The change in {path} is lost. This cannot be undone.', {
          path: action.path,
        }),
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
      const hash = await this.withoutHooks.offer(
        'commit',
        () => SourceControlService.Commit(worktree, message),
        () => SourceControlService.CommitWithoutHooks(worktree, message),
      );
      this.toasts.show(this.i18n.t('Committed {hash}', { hash: hash.slice(0, 7) }), 'success');
    });
  }

  /** Pushes the branch, then reads its pull request and builds again. */
  async push(): Promise<boolean> {
    const task = this.tasks.selectedTask();
    const pushed = await this.run(async (worktree) => {
      await this.withoutHooks.offer(
        'push',
        () => SourceControlService.Push(worktree),
        () => SourceControlService.PushWithoutHooks(worktree),
      );
      this.toasts.show('Pushed', 'success');
    });
    if (pushed && task) {
      void this.reviews.load(task);
    }
    return pushed;
  }

  /**
   * Brings the commits of the upstream in by fast-forward. A branch that
   * diverged is offered a rebase instead of a merge commit.
   */
  async pull(): Promise<boolean> {
    const pulled = await this.run(async (worktree) => {
      try {
        await this.withoutHooks.offer(
          'pull',
          () => SourceControlService.Pull(worktree),
          () => SourceControlService.PullWithoutHooks(worktree),
        );
        this.toasts.show('Pulled', 'success');
      } catch (error) {
        const failure = readFailure(error);
        if (failure.kind !== 'conflict') {
          throw error;
        }
        this.toasts.show(`${failure.message}.`, 'error', {
          label: 'Rebase on it',
          run: () => void this.pullRebase(),
        });
      }
    });
    this.afterSynchronization();
    return pulled;
  }

  /** Replays the commits of the branch on top of its upstream. */
  async pullRebase(): Promise<void> {
    await this.run(async (worktree) => {
      await this.withoutHooks.offer(
        'rebase',
        () => SourceControlService.PullRebase(worktree),
        () => SourceControlService.PullRebaseWithoutHooks(worktree),
      );
      this.toasts.show('Rebased on the upstream', 'success');
    });
    this.afterSynchronization();
  }

  /** Switches the worktree to a branch, local or only on the remote. */
  async switchBranch(name: string): Promise<boolean> {
    const switched = await this.run(async (worktree) => {
      await SourceControlService.CheckoutBranch(worktree, name);
      this.toasts.show(this.i18n.t('Switched to {name}', { name }), 'success');
    });
    this.afterSynchronization();
    return switched;
  }

  /** Fetches the remotes of the repository of the task on screen. */
  async fetch(): Promise<void> {
    const worktreePath = this.tasks.selectedTask()?.worktreePath;
    if (!worktreePath) {
      return;
    }
    try {
      await this.fetches.fetch(worktreePath);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Pulled commits move the history and may change the pull request. */
  private afterSynchronization(): void {
    this.fetches.generation.update((generation) => generation + 1);
    const task = this.tasks.selectedTask();
    if (task) {
      void this.reviews.load(task);
    }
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

import { Component, computed, inject, linkedSignal, signal } from '@angular/core';
import { Dialogs } from '@wailsio/runtime';
import type { BoardPullRequest } from '@backend/features/reviews';
import { ToastStore } from '@core/notifications/toast-store';
import { readCloneFolder } from '@core/workspace/clone-folder';
import { ProjectsStore } from '@core/workspace/projects-store';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { PullRequestBoardStore } from '../pull-request-board-store';

/**
 * Asks before opening a pull request that Overdrive cannot show yet: it
 * offers to make a worktree on its branch, or, when no project has its
 * repository, to clone it into a folder the user chooses, or to add a clone
 * they already have. Then it takes them to the new workspace.
 */
@Component({
  selector: 'app-open-pull-request-dialog',
  imports: [TranslatePipe, DialogFrame, Icon],
  templateUrl: './open-pull-request-dialog.html',
  styleUrl: './open-pull-request-dialog.css',
})
export class OpenPullRequestDialog {
  private readonly store = inject(PullRequestBoardStore);
  private readonly projects = inject(ProjectsStore);
  private readonly toasts = inject(ToastStore);

  protected readonly pullRequest = this.store.opening;
  protected readonly project = computed(() => {
    const pull = this.pullRequest();
    return pull?.projectId ? this.projects.find(pull.projectId) : undefined;
  });
  protected readonly repositoryName = computed(() => {
    const repository = this.pullRequest()?.repository;
    return repository ? `${repository.owner}/${repository.name}` : '';
  });
  protected readonly url = linkedSignal(() => {
    const pull = this.pullRequest();
    return pull ? this.store.cloneAddressOf(pull) : '';
  });
  protected readonly parentFolder = signal(readCloneFolder());
  protected readonly working = signal(false);

  protected readonly canConfirm = computed(
    () =>
      !this.working() &&
      (this.project() !== undefined || (this.url().trim() !== '' && this.parentFolder() !== '')),
  );
  protected readonly confirmLabel = computed(() => {
    if (this.project()) {
      return this.working() ? 'Creating…' : 'Create the worktree';
    }
    return this.working() ? 'Cloning…' : 'Clone and open';
  });

  protected async chooseParentFolder(): Promise<void> {
    const path = await this.chooseFolder('Clone into');
    if (path) {
      this.parentFolder.set(path);
    }
  }

  protected async confirm(pull: BoardPullRequest): Promise<void> {
    if (!this.canConfirm()) {
      return;
    }
    await this.work(() =>
      this.project()
        ? this.store.openBranch(pull)
        : this.store.cloneAndOpen(pull, this.url().trim(), this.parentFolder()),
    );
  }

  protected async addExisting(pull: BoardPullRequest): Promise<void> {
    const folder = await this.chooseFolder('Choose the clone');
    if (folder) {
      await this.work(() => this.store.addAndOpen(pull, folder));
    }
  }

  protected close(): void {
    this.store.opening.set(undefined);
  }

  private async work(action: () => Promise<void>): Promise<void> {
    this.working.set(true);
    try {
      await action();
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.working.set(false);
    }
  }

  private async chooseFolder(title: string): Promise<string> {
    const path = await Dialogs.OpenFile({
      Title: title,
      CanChooseDirectories: true,
      CanChooseFiles: false,
      ButtonText: 'Choose',
    });
    return path && !Array.isArray(path) ? path : '';
  }
}

import { Component, computed, effect, inject, input, signal } from '@angular/core';
import { Service as SourceControlService, type Status } from '@backend/features/sourcecontrol';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { BranchMenu } from '@core/workspace/branch-menu';
import { FetchStore } from '@core/workspace/fetch-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { BranchButton } from '@shared/branch-button/branch-button';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { SourceControlActions } from '../source-control-actions';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The branch, switched from its menu, its upstream, and the fetch, pull and push buttons. */
@Component({
  selector: 'app-branch-status',
  imports: [BranchButton, Icon, IconButton, TranslatePipe],
  templateUrl: './branch-status.html',
  styleUrl: './branch-status.css',
})
export class BranchStatus {
  readonly worktreePath = input.required<string>();
  private readonly actions = inject(SourceControlActions);
  private readonly changes = inject(WorktreeChangesStore);
  private readonly i18n = inject(I18nStore);
  private readonly branchMenu = inject(BranchMenu);
  protected readonly fetches = inject(FetchStore);
  protected readonly status = signal<Status>({
    branch: '',
    upstream: '',
    ahead: 0,
    behind: 0,
    upstreamGone: false,
    canPush: false,
  });
  protected readonly busy = signal(false);

  protected readonly tracking = computed(() => {
    const status = this.status();
    return status.upstream !== '' && !status.upstreamGone;
  });
  protected readonly hasSomethingToPush = computed(() => {
    const status = this.status();
    return status.canPush && (!this.tracking() || status.ahead > 0);
  });
  protected readonly hasSomethingToPull = computed(
    () => this.tracking() && this.status().behind > 0,
  );

  protected readonly upstreamText = computed(() => {
    const status = this.status();
    if (status.upstreamGone) {
      return this.i18n.t('{upstream} is gone', { upstream: status.upstream });
    }
    if (status.upstream) {
      return status.ahead === 0 && status.behind === 0
        ? this.i18n.t('{upstream} · up to date', { upstream: status.upstream })
        : status.upstream;
    }
    return this.i18n.t(status.canPush ? 'not pushed yet' : 'no remote');
  });

  protected readonly pushHint = computed(() => {
    const status = this.status();
    if (!status.canPush) {
      return this.i18n.t(
        status.branch ? 'No origin remote to push to' : 'A detached HEAD cannot be pushed',
      );
    }
    if (!this.tracking()) {
      return this.i18n.t('Push to origin');
    }
    return status.ahead > 0
      ? this.i18n.t('Push {count} commits to {upstream}', {
          count: status.ahead,
          upstream: status.upstream,
        })
      : this.i18n.t('Nothing to push: {upstream} has every commit', { upstream: status.upstream });
  });

  protected readonly pullHint = computed(() => {
    const status = this.status();
    if (!this.tracking()) {
      return this.i18n.t('The branch has no upstream to pull from');
    }
    return status.behind > 0
      ? this.i18n.t('Pull {count} commits from {upstream}', {
          count: status.behind,
          upstream: status.upstream,
        })
      : this.i18n.t('Nothing to pull from {upstream} since the last fetch', {
          upstream: status.upstream,
        });
  });

  constructor() {
    effect(() => {
      // A commit, a fetch or a pull change what the branch has to send or get.
      this.changes.staged();
      this.fetches.generation();
      void this.load(this.worktreePath());
    });
  }

  protected fetch(): Promise<void> {
    return this.during(() => this.actions.fetch());
  }

  protected pull(): Promise<void> {
    return this.during(() => this.actions.pull());
  }

  protected push(): Promise<void> {
    return this.during(() => this.actions.push());
  }

  /** Lists the local branches, then the remote ones, under the branch name. */
  protected chooseBranch(button: HTMLElement): Promise<void> {
    return this.branchMenu.open(button, this.worktreePath(), (branch) => ({
      label: branch.name,
      icon: branch.current ? 'check' : 'branch',
      hint: branch.checkedOutElsewhere ? this.i18n.t('in another worktree') : branch.remote,
      disabled: branch.current || branch.checkedOutElsewhere,
      run: () => void this.during(() => this.actions.switchBranch(branch.name)),
    }));
  }

  private async during(operation: () => Promise<unknown>): Promise<void> {
    this.busy.set(true);
    try {
      await operation();
      await this.load(this.worktreePath());
    } finally {
      this.busy.set(false);
    }
  }

  private async load(worktreePath: string): Promise<void> {
    if (inDesktopHost() && worktreePath) {
      this.status.set(await SourceControlService.Status(worktreePath));
    }
  }
}

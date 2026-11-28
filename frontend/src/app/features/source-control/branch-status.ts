import { Component, computed, effect, inject, input, signal } from '@angular/core';
import { Service as SourceControlService, type Status } from '@backend/features/sourcecontrol';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { FetchStore } from '@core/workspace/fetch-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { SourceControlActions } from './source-control-actions';

/** The branch, its upstream, and the fetch, pull and push buttons. */
@Component({
  selector: 'app-branch-status',
  imports: [Icon, IconButton],
  templateUrl: './branch-status.html',
  styleUrl: './branch-status.css',
})
export class BranchStatus {
  readonly worktreePath = input.required<string>();
  private readonly actions = inject(SourceControlActions);
  private readonly changes = inject(WorktreeChangesStore);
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
      return `${status.upstream} is gone`;
    }
    if (status.upstream) {
      return status.ahead === 0 && status.behind === 0
        ? `${status.upstream} · up to date`
        : status.upstream;
    }
    return status.canPush ? 'not pushed yet' : 'no remote';
  });

  protected readonly pushHint = computed(() => {
    const status = this.status();
    if (!status.canPush) {
      return status.branch ? 'No origin remote to push to' : 'A detached HEAD cannot be pushed';
    }
    if (!this.tracking()) {
      return 'Push to origin';
    }
    return status.ahead > 0
      ? `Push ${commits(status.ahead)} to ${status.upstream}`
      : `Nothing to push: ${status.upstream} has every commit`;
  });

  protected readonly pullHint = computed(() => {
    const status = this.status();
    if (!this.tracking()) {
      return 'The branch has no upstream to pull from';
    }
    return status.behind > 0
      ? `Pull ${commits(status.behind)} from ${status.upstream}`
      : `Nothing to pull from ${status.upstream} since the last fetch`;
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

function commits(count: number): string {
  return count === 1 ? '1 commit' : `${count} commits`;
}

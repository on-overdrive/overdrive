import { inject, Injectable } from '@angular/core';
import { ConfirmationStore } from './confirmation-store';
import { readFailure } from '@core/runtime/failure';

/** What the hooks of a project may stop. */
export type HookedAction =
  'commit' | 'push' | 'merge' | 'rebase' | 'pull' | 'rename' | 'delete' | 'restore';

const INTEGRATION =
  'It ran in a sandbox, without network, since an agent in one could have changed it. The branch is as it was. Without the hooks, nothing checks the commits that come in.';
const REMOTE_BRANCHES =
  'It ran in a sandbox, without network, since an agent in one could have changed it. The branch is as it was, here and on the remote. Without the hooks, nothing checks this change, nor those of the other branches chosen with this one.';

const MESSAGES: Record<HookedAction, string> = {
  commit:
    'It ran in a sandbox, without network, since an agent in one could have changed it. Without the hooks, nothing checks the commit.',
  push: 'It ran in a sandbox, without network, since an agent in one could have changed it. Without the hooks, nothing checks the push, and the files of Git LFS are not sent.',
  merge: INTEGRATION,
  rebase: INTEGRATION,
  pull: INTEGRATION,
  rename:
    'It ran in a sandbox, without network, since an agent in one could have changed it. The branch has its old name, here and on the remote. Without the hooks, nothing checks the push.',
  delete: REMOTE_BRANCHES,
  restore: REMOTE_BRANCHES,
};

const TITLE = 'A git hook of the project failed';

const LABELS: Record<HookedAction, string> = {
  commit: 'Commit without hooks',
  push: 'Push without hooks',
  merge: 'Merge without hooks',
  rebase: 'Rebase without hooks',
  pull: 'Pull without hooks',
  rename: 'Rename without hooks',
  delete: 'Delete without hooks',
  restore: 'Restore without hooks',
};

/** Offers to do without its hooks what a hook stopped. The rest of git still runs in its sandbox. */
@Injectable({ providedIn: 'root' })
export class WithoutHooks {
  private readonly confirmations = inject(ConfirmationStore);

  /** Runs an action, then again without hooks if the user chooses to. */
  async offer<Result>(
    action: HookedAction,
    attempt: () => Promise<Result>,
    withoutHooks: () => Promise<Result>,
  ): Promise<Result> {
    try {
      return await attempt();
    } catch (error) {
      const failure = readFailure(error);
      if (failure.kind !== 'hookFailed') {
        throw error;
      }
      const confirmed = await this.confirmations.ask({
        title: TITLE,
        message: MESSAGES[action],
        details: [failure.message, failure.details].filter(Boolean).join('\n\n'),
        confirmLabel: LABELS[action],
        tone: 'danger',
      });
      if (!confirmed) {
        throw error;
      }
    }
    return withoutHooks();
  }
}

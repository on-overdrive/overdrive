import { inject, Injectable } from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { readFailure } from '@core/runtime/failure';

/** What the hooks of a project may stop. */
export type HookedAction = 'commit' | 'push';

const MESSAGES: Record<HookedAction, string> = {
  commit:
    'It ran in a sandbox, without network, since an agent in one could have changed it. Without the hooks, nothing checks the commit.',
  push: 'It ran in a sandbox, without network, since an agent in one could have changed it. Without the hooks, nothing checks the push, and the files of Git LFS are not sent.',
};

const TITLE = 'A git hook of the project failed';

const LABELS: Record<HookedAction, string> = {
  commit: 'Commit without hooks',
  push: 'Push without hooks',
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

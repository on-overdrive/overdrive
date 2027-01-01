import { inject, Injectable } from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { readFailure, type FailureKind } from '@core/runtime/failure';

/** What the hooks of a project may stop. */
export type HookedAction = 'commit' | 'push';

const MESSAGES: Record<HookedAction, Partial<Record<FailureKind, string>>> = {
  commit: {
    hookFailed:
      'It ran in a sandbox, without network, since an agent in one could have changed it. Without the hooks, nothing checks the commit.',
    sandboxUnavailable:
      'The hooks of this project only run in a sandbox, since an agent in one could have changed them. Without the hooks, nothing checks the commit.',
  },
  push: {
    hookFailed:
      'It ran in a sandbox, without network, since an agent in one could have changed it. Without the hooks, nothing checks the push, and the files of Git LFS are not sent.',
    sandboxUnavailable:
      'The hooks of this project only run in a sandbox, since an agent in one could have changed them. Without the hooks, nothing checks the push, and the files of Git LFS are not sent.',
  },
};

const TITLES: Partial<Record<FailureKind, string>> = {
  hookFailed: 'A git hook of the project failed',
  sandboxUnavailable: 'The git hooks of the project could not run',
};

const LABELS: Record<HookedAction, string> = {
  commit: 'Commit without hooks',
  push: 'Push without hooks',
};

/** Offers to do without its hooks what a hook, or its sandbox, stopped. */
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
      const message = MESSAGES[action][failure.kind];
      const title = TITLES[failure.kind];
      if (!message || !title) {
        throw error;
      }
      const confirmed = await this.confirmations.ask({
        title,
        message,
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

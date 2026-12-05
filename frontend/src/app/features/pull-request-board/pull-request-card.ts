import { Component, computed, inject, input, signal } from '@angular/core';
import type { BoardPullRequest } from '@backend/features/reviews';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { ProjectAvatar } from '@shared/project-avatar';
import { forgeLook } from '@shared/review-states';
import { timeSince } from '@shared/time-since';
import { PullRequestBoardStore } from './pull-request-board-store';
import { PullRequestStatus } from './pull-request-status';
import { FEEDBACK_SENTENCES } from './review-looks';
import { ReviewerChips } from './reviewer-chips';

/** A pull request of the board: where it stands, who reviewed it, what to do. */
@Component({
  selector: 'app-pull-request-card',
  imports: [TranslatePipe, Icon, IconButton, ProjectAvatar, PullRequestStatus, ReviewerChips],
  templateUrl: './pull-request-card.html',
  styleUrl: './pull-request-card.css',
})
export class PullRequestCard {
  readonly pullRequest = input.required<BoardPullRequest>();
  /** Whether the author is shown: the user's own pull requests leave it out. */
  readonly showAuthor = input(true);

  protected readonly store = inject(PullRequestBoardStore);
  private readonly projects = inject(ProjectsStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  protected readonly busy = signal(false);

  protected readonly project = computed(() => this.projects.find(this.pullRequest().projectId));
  protected readonly forge = computed(() => forgeLook(this.pullRequest().repository.provider));
  /** "Open in GitHub", following the forge of the pull request. */
  protected readonly openLabel = computed(() =>
    this.i18n.t('Open in {forge}', { forge: this.forge()?.name ?? '' }),
  );
  protected readonly updated = computed(() =>
    timeSince(this.pullRequest().updatedAt, this.i18n.language()),
  );
  protected readonly hasWorkspace = computed(
    () => this.store.workspaceOf(this.pullRequest()) !== undefined,
  );

  protected readonly feedback = computed(() => {
    const feedback = this.pullRequest().latestFeedback;
    if (!feedback) {
      return null;
    }
    return {
      sentence: FEEDBACK_SENTENCES[feedback.kind] ?? FEEDBACK_SENTENCES['comment'],
      author: feedback.author,
      when: timeSince(feedback.at, this.i18n.language()),
    };
  });

  protected async run(action: (pullRequest: BoardPullRequest) => Promise<void>): Promise<void> {
    this.busy.set(true);
    try {
      await action(this.pullRequest());
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.busy.set(false);
    }
  }

  protected readonly openBranch = (pullRequest: BoardPullRequest) =>
    this.store.openBranch(pullRequest);
  /** Asks how the agent reviews the pull request before starting it. */
  protected review(pullRequest: BoardPullRequest): void {
    this.store.reviewing.set(pullRequest);
  }
}

import { Component, computed, inject, input, signal } from '@angular/core';
import type { BoardPullRequest } from '@backend/features/reviews';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import { forgeLook } from '@shared/review-states';
import { timeSince } from '@shared/time-since';
import { PullRequestBoardStore } from '../pull-request-board-store';
import { PullRequestStatus } from '../pull-request-status/pull-request-status';
import { FEEDBACK_SENTENCES } from '../review-looks';
import { ReviewerChips } from '../reviewer-chips/reviewer-chips';

/** A pull request of the board: where it stands, who reviewed it, what to do. */
@Component({
  selector: 'app-pull-request-card',
  imports: [TranslatePipe, Icon, IconButton, ProjectAvatar, PullRequestStatus, ReviewerChips],
  templateUrl: './pull-request-card.html',
  styleUrl: './pull-request-card.css',
  host: {
    role: 'button',
    tabindex: '0',
    '[attr.aria-label]': 'openTitle()',
    '[title]': 'openTitle()',
    '(click)': 'openOnClick($event)',
    '(keydown.enter)': 'openOnClick($event)',
  },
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
  /** What a click on the card does. */
  protected readonly openTitle = computed(() => {
    const pull = this.pullRequest();
    if (!pull.branch) {
      return this.openLabel();
    }
    if (this.store.workspaceOf(pull)) {
      return this.i18n.t('Show the workspace of the branch');
    }
    return this.i18n.t(
      pull.projectId ? 'Open the branch in a worktree' : 'Clone the repository and open the branch',
    );
  });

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

  /** Opens the pull request in Overdrive, unless the click was on a button of the card. */
  protected openOnClick(event: Event): void {
    const target = event.target as Element | null;
    if (this.busy() || target?.closest('button, a, input')) {
      return;
    }
    void this.run((pullRequest) => this.store.open(pullRequest));
  }
  /** Asks how the agent reviews the pull request before starting it. */
  protected review(pullRequest: BoardPullRequest): void {
    this.store.reviewing.set(pullRequest);
  }
}

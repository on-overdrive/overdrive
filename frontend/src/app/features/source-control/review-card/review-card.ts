import { Component, computed, inject, input, signal } from '@angular/core';
import type { Task } from '@backend/domain';
import { AutomergeStore } from '@core/integrations/automerge-store';
import { BabysitterStore } from '@core/integrations/babysitter-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { forgeLook, pullRequestLook } from '@shared/review-states';
import { AutomergeRow } from '../automerge-row/automerge-row';
import { BabysitterRow } from '../babysitter-row/babysitter-row';
import { BuildRow } from '../build-row/build-row';
import { PullRequestForm } from '../pull-request-form/pull-request-form';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { openExternalUrl } from '@core/runtime/external-link';

/** Where the branch stands: its pull request, opened from here, and its builds. */
@Component({
  selector: 'app-review-card',
  imports: [
    TranslatePipe,
    Icon,
    IconButton,
    BuildRow,
    PullRequestForm,
    BabysitterRow,
    AutomergeRow,
  ],
  host: { '[hidden]': 'nothingToFollow()' },
  templateUrl: './review-card.html',
  styleUrl: './review-card.css',
})
export class ReviewCard {
  readonly task = input.required<Task>();
  protected readonly reviews = inject(ReviewsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly composing = signal(false);
  protected readonly startingBuild = signal(false);

  protected readonly review = computed(() => this.reviews.reviewOf(this.task().id));
  protected readonly loading = computed(() => this.reviews.loading().has(this.task().id));
  protected readonly pullRequest = computed(() => {
    const pullRequest = this.review()?.pullRequest;
    return pullRequest ? { ...pullRequest, look: pullRequestLook(pullRequest) } : null;
  });
  private readonly babysitter = inject(BabysitterStore);
  /**
   * An open pull request on a connected GitHub, GitLab or Gitea can be
   * babysat; one already babysat stays shown, to see what was done and to stop it.
   */
  protected readonly canBabysit = computed(() => {
    const review = this.review();
    const state = review?.pullRequest?.state;
    const open = state === 'open' || state === 'draft';
    return (
      (review?.canOpenPullRequest === true && open) ||
      this.babysitter.statuses()[this.task().id] !== undefined
    );
  });
  private readonly automerge = inject(AutomergeStore);
  /**
   * An open pull request on a connected GitHub, GitLab or Gitea can merge
   * automatically; one already set to stays shown, to follow and stop it.
   */
  protected readonly canMerge = computed(() => {
    const review = this.review();
    const state = review?.pullRequest?.state;
    const open = state === 'open' || state === 'draft';
    return (
      (review?.canOpenPullRequest === true && open) ||
      this.automerge.statuses()[this.task().id] !== undefined
    );
  });
  protected readonly forgeName = computed(() => {
    const repository = this.review()?.repository;
    return repository ? (forgeLook(repository.provider)?.name ?? repository.host) : '';
  });
  /**
   * Hidden when no connected forge hosts the repository and no Jenkins job
   * follows it: a forge that is not set up is not mentioned.
   */
  protected readonly nothingToFollow = computed(() => {
    const review = this.review();
    return (
      !this.reviews.anyConnected() ||
      (review !== undefined &&
        !review.canOpenPullRequest &&
        !review.pullRequest &&
        (review.builds ?? []).length === 0 &&
        (review.problems ?? []).length === 0)
    );
  });

  protected refresh(): void {
    void this.reviews.load(this.task());
  }

  protected openPullRequest(): void {
    const url = this.pullRequest()?.url;
    if (url) {
      void openExternalUrl(url);
    }
  }

  protected async startBuild(): Promise<void> {
    this.startingBuild.set(true);
    try {
      await this.reviews.startBuild(this.task());
      this.toasts.show('Build started', 'success');
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.startingBuild.set(false);
    }
  }
}

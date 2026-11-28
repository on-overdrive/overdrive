import { Component, computed, inject, input, signal } from '@angular/core';
import { Browser } from '@wailsio/runtime';
import type { Task } from '@backend/domain';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { pullRequestLook } from '@shared/review-states';
import { BuildRow } from './build-row';
import { PullRequestForm } from './pull-request-form';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { I18nStore } from '@shared/i18n/i18n-store';

const FORGE_NAMES: Record<string, string> = { github: 'GitHub', gitea: 'Gitea' };

/** Where the branch stands: its pull request, opened from here, and its builds. */
@Component({
  selector: 'app-review-card',
  imports: [TranslatePipe, Icon, IconButton, BuildRow, PullRequestForm],
  host: { '[hidden]': 'withoutRemote()' },
  templateUrl: './review-card.html',
  styleUrl: './review-card.css',
})
export class ReviewCard {
  readonly task = input.required<Task>();
  protected readonly reviews = inject(ReviewsStore);
  private readonly i18n = inject(I18nStore);
  private readonly panels = inject(PanelsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly composing = signal(false);
  protected readonly startingBuild = signal(false);

  protected readonly review = computed(() => this.reviews.reviewOf(this.task().id));
  protected readonly loading = computed(() => this.reviews.loading().has(this.task().id));
  protected readonly pullRequest = computed(() => {
    const pullRequest = this.review()?.pullRequest;
    return pullRequest ? { ...pullRequest, look: pullRequestLook(pullRequest) } : null;
  });
  protected readonly forgeName = computed(() => {
    const repository = this.review()?.repository;
    return repository ? (FORGE_NAMES[repository.provider] ?? repository.host) : '';
  });
  /** Whether the card has nothing to show but an invitation to connect. */
  protected readonly unconnected = computed(() => {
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

  /** A branch without an origin remote has nothing to follow. */
  protected readonly withoutRemote = computed(() => {
    const review = this.review();
    return review !== undefined && review.repository.host === '' && this.unconnected();
  });
  protected readonly hint = computed(() => {
    const host = this.review()?.repository.host;
    return !this.reviews.anyConnected() || !host
      ? this.i18n.t(
          'Connect GitHub, Gitea or Jenkins to follow the pull request and the builds of this branch.',
        )
      : this.i18n.t('{host} is not connected, and the project has no Jenkins job.', { host });
  });

  protected refresh(): void {
    void this.reviews.load(this.task());
  }

  protected openPullRequest(): void {
    const url = this.pullRequest()?.url;
    if (url) {
      void Browser.OpenURL(url);
    }
  }

  protected openSettings(): void {
    this.panels.openSettings('gitServer');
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

import { Component, computed, inject, input } from '@angular/core';
import type { Review } from '@backend/features/reviews';
import { buildLook, pullRequestLook } from '../review-states';
import { I18nStore } from '../i18n/i18n-store';
import { Icon, type IconName } from '../icon/icon';
import { TranslatePipe } from '../i18n/translate-pipe';

/**
 * The pull request and the builds of a branch as small marks: one per build
 * server, GitHub checks, GitLab pipelines and Jenkins apart, coloured by its state.
 */
/** The icon of each build server, so GitHub checks, GitLab pipelines and Jenkins read apart. */
const SOURCE_ICONS: Record<string, IconName> = {
  github: 'github',
  gitlab: 'gitlab',
  jenkins: 'build',
  sonar: 'gauge',
};

@Component({
  selector: 'app-review-indicator',
  imports: [TranslatePipe, Icon],
  templateUrl: './review-indicator.html',
  styleUrl: './review-indicator.css',
})
export class ReviewIndicator {
  readonly review = input<Review | undefined>();
  private readonly i18n = inject(I18nStore);

  protected readonly pullRequest = computed(() => {
    const pullRequest = this.review()?.pullRequest;
    return pullRequest ? { number: pullRequest.number, look: pullRequestLook(pullRequest) } : null;
  });

  protected readonly builds = computed(() =>
    (this.review()?.builds ?? [])
      .filter((build) => build.status !== 'none')
      .map((build) => {
        const look = buildLook(build.status);
        const source = SOURCE_ICONS[build.provider];
        return {
          key: build.provider + build.name,
          // The icon tells where the build runs; the colour how it goes.
          icon: source ?? look.icon,
          color: look.color,
          running: build.status === 'running',
          title: `${build.name}: ${this.i18n.t(look.label)} · ${build.summary}`,
        };
      }),
  );
}

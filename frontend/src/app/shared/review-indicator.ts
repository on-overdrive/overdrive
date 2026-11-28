import { Component, computed, input } from '@angular/core';
import type { Review } from '@backend/features/reviews';
import { buildLook, pullRequestLook, worstBuildStatus } from './review-states';
import { Icon } from './icon';
import { TranslatePipe } from './i18n/translate-pipe';

/** The pull request and the builds of a branch, as two small marks. */
@Component({
  selector: 'app-review-indicator',
  imports: [TranslatePipe, Icon],
  template: `
    @if (pullRequest(); as pullRequest) {
      <span
        class="mark"
        [style.color]="pullRequest.look.color"
        [title]="
          '{state} pull request #{number}'
            | t: { state: (pullRequest.look.label | t), number: pullRequest.number }
        "
      >
        <app-icon [name]="pullRequest.look.icon" [size]="12" />
        <span class="number">#{{ pullRequest.number }}</span>
      </span>
    }
    @if (build(); as build) {
      <span class="mark" [style.color]="build.color" [title]="build.title">
        <app-icon [name]="build.icon" [size]="12" />
      </span>
    }
  `,
  styles: `
    :host {
      display: inline-flex;
      flex: none;
      align-items: center;
      gap: var(--space-3);
    }
    .mark {
      display: inline-flex;
      align-items: center;
      gap: 2px;
    }
    .number {
      font-family: var(--font-mono);
      font-size: var(--text-xs);
    }
  `,
})
export class ReviewIndicator {
  readonly review = input<Review | undefined>();

  protected readonly pullRequest = computed(() => {
    const pullRequest = this.review()?.pullRequest;
    return pullRequest ? { number: pullRequest.number, look: pullRequestLook(pullRequest) } : null;
  });

  protected readonly build = computed(() => {
    const builds = this.review()?.builds ?? [];
    const status = worstBuildStatus(builds);
    if (!status) {
      return null;
    }
    const look = buildLook(status);
    const details = builds.map((build) => `${build.name}: ${build.summary}`).join('\n');
    return { ...look, title: `Build ${look.label.toLowerCase()}\n${details}` };
  });
}

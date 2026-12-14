import { Component, computed, inject, input } from '@angular/core';
import type { Review } from '@backend/features/reviews';
import { buildLook, pullRequestLook } from './review-states';
import { I18nStore } from './i18n/i18n-store';
import { Icon, type IconName } from './icon';
import { TranslatePipe } from './i18n/translate-pipe';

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
    @for (build of builds(); track build.key) {
      <span
        class="mark"
        [class.running]="build.running"
        [style.color]="build.color"
        [title]="build.title"
        [attr.aria-label]="build.title"
      >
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
    /* A build under way breathes, so it is told from a pending one. */
    .running {
      animation: breathe 1.6s ease-in-out infinite;
    }
    @keyframes breathe {
      50% {
        opacity: 0.45;
      }
    }
    @media (prefers-reduced-motion: reduce) {
      .running {
        animation: none;
      }
    }
    .number {
      font-family: var(--font-mono);
      font-size: var(--text-xs);
    }
  `,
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

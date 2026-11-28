import { Component, computed, input } from '@angular/core';
import type { BoardPullRequest } from '@backend/features/reviews';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { buildLook } from '@shared/review-states';
import { DECISION_LOOKS } from './review-looks';

/** The marks of a pull request: decision, checks, conflicts, comments and Claude. */
@Component({
  selector: 'app-pull-request-status',
  imports: [TranslatePipe, Icon],
  template: `
    @let pull = pullRequest();
    <span class="badge" [style.--badge-color]="decision().color">
      <app-icon [name]="decision().icon" [size]="12" />
      {{ decision().label | t }}
      @if (pull.approvals > 1) {
        <span class="count">×{{ pull.approvals }}</span>
      }
    </span>
    @if (checks(); as checks) {
      <span
        class="mark"
        [style.color]="checks.color"
        [title]="'Checks: {state}' | t: { state: (checks.label | t) }"
      >
        <app-icon [name]="checks.icon" [size]="12" />
      </span>
    }
    @if (pull.hasConflicts) {
      <span class="badge" style="--badge-color: var(--color-warning)">
        <app-icon name="warning" [size]="12" /> {{ 'Conflicts' | t }}
      </span>
    }
    @if (pull.reviewedByClaude) {
      <span
        class="badge"
        style="--badge-color: var(--color-accent)"
        [title]="'A review or a comment comes from Claude' | t"
      >
        <app-icon name="sparkle" [size]="12" /> {{ 'Claude' | t }}
      </span>
    }
    <span class="spacer"></span>
    @if (pull.comments > 0) {
      <span class="mark" [title]="'{count} comments' | t: { count: pull.comments }">
        <app-icon name="comment" [size]="12" /> {{ pull.comments }}
      </span>
    }
    @if (pull.additions + pull.deletions > 0) {
      <span class="size">
        <span class="addition">+{{ pull.additions }}</span>
        <span class="deletion">−{{ pull.deletions }}</span>
      </span>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: var(--space-2);
      font-size: var(--text-xs);
    }
    .badge {
      display: inline-flex;
      align-items: center;
      gap: 3px;
      padding: 1px 6px;
      border-radius: var(--radius-sm);
      background: color-mix(in srgb, var(--badge-color) 14%, transparent);
      color: var(--badge-color);
      font-weight: 600;
    }
    .count {
      font-family: var(--font-mono);
    }
    .mark {
      display: inline-flex;
      align-items: center;
      gap: 2px;
      color: var(--color-text-muted);
    }
    .spacer {
      flex: 1;
    }
    .size {
      font-family: var(--font-mono);
      display: inline-flex;
      gap: 4px;
    }
    .addition {
      color: var(--color-diff-addition-strong);
    }
    .deletion {
      color: var(--color-diff-deletion-strong);
    }
  `,
})
export class PullRequestStatus {
  readonly pullRequest = input.required<BoardPullRequest>();

  protected readonly decision = computed(
    () => DECISION_LOOKS[this.pullRequest().decision] ?? DECISION_LOOKS['waiting'],
  );

  protected readonly checks = computed(() => {
    const status = this.pullRequest().checks;
    return status === 'none' ? null : buildLook(status);
  });
}

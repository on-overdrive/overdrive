import { Component, computed, inject, input, output } from '@angular/core';
import type { BoardPullRequest } from '@backend/features/reviews';
import { Icon } from '@shared/icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { buildLook } from '@shared/review-states';
import { DECISION_LOOKS } from './review-looks';

/**
 * The marks of a pull request: decision, checks, conflicts, comments and
 * Claude. The checks mark names the first failing check and opens the checks.
 */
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
      <button
        type="button"
        class="mark checks"
        [style.color]="checks.color"
        [title]="checksTitle()"
        (click)="checksPressed.emit()"
      >
        <app-icon [name]="checks.icon" [size]="12" />
        @if (pull.failingChecks?.length) {
          <span class="failing">{{ pull.failingChecks?.[0] }}</span>
          @if ((pull.failingChecks?.length ?? 0) > 1) {
            <span class="count">+{{ (pull.failingChecks?.length ?? 0) - 1 }}</span>
          }
        }
      </button>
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
    .checks {
      max-width: 160px;
      padding: 0;
      border: 0;
      background: none;
      font: inherit;
      cursor: pointer;
    }
    .checks:hover {
      text-decoration: underline;
    }
    .failing {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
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
  readonly checksPressed = output();

  private readonly i18n = inject(I18nStore);

  protected readonly decision = computed(
    () => DECISION_LOOKS[this.pullRequest().decision] ?? DECISION_LOOKS['waiting'],
  );

  /** "Checks: Failing · 1 of 3 checks passed · lint, test". */
  protected readonly checksTitle = computed(() => {
    const pull = this.pullRequest();
    const look = buildLook(pull.checks);
    return [
      this.i18n.t('Checks: {state}', { state: this.i18n.t(look.label) }),
      pull.checksSummary,
      (pull.failingChecks ?? []).join(', '),
    ]
      .filter((part) => part !== '')
      .join(' · ');
  });

  protected readonly checks = computed(() => {
    const status = this.pullRequest().checks;
    return status === 'none' ? null : buildLook(status);
  });
}

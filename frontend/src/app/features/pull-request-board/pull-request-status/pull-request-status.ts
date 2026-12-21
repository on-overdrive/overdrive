import { Component, computed, inject, input, output } from '@angular/core';
import type { BoardPullRequest } from '@backend/features/reviews';
import { Icon } from '@shared/icon/icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { buildLook } from '@shared/review-states';
import { DECISION_LOOKS } from '../review-looks';

/**
 * The marks of a pull request: decision, checks, conflicts, comments and
 * Claude. The checks mark names the first failing check and opens the checks.
 */
@Component({
  selector: 'app-pull-request-status',
  imports: [TranslatePipe, Icon],
  templateUrl: './pull-request-status.html',
  styleUrl: './pull-request-status.css',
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

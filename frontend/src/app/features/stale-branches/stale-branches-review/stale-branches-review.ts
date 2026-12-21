import { Component, input, model } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { branchLabel, type DeletionSummary, type ProjectBranch } from '../stale-branches';

/**
 * What deleting the chosen branches means, before they go: the safe ones,
 * those on a remote, and those whose commits nothing else holds, which the
 * user acknowledges.
 */
@Component({
  selector: 'app-stale-branches-review',
  imports: [TranslatePipe, Icon],
  templateUrl: './stale-branches-review.html',
  styleUrl: './stale-branches-review.css',
})
export class StaleBranchesReview {
  readonly summary = input.required<DeletionSummary>();
  /** How many branches go. */
  readonly count = input.required<number>();
  /** Whether the user accepts to lose the commits found nowhere else. */
  readonly acknowledged = model(false);

  protected names(branches: ProjectBranch[]): string {
    return branches.map(({ branch }) => branchLabel(branch)).join(', ');
  }
}

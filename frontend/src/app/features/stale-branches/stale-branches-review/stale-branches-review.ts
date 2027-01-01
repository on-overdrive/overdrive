import { Component, inject, model } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { branchLabel, type ProjectBranch } from '../stale-branches';
import { StaleBranchesSelection } from '../stale-branches-selection';

/**
 * What deleting the ticked branches loses, read before they go. Losing
 * commits found nowhere else has to be acknowledged.
 */
@Component({
  selector: 'app-stale-branches-review',
  imports: [TranslatePipe, Icon],
  templateUrl: './stale-branches-review.html',
  styleUrl: './stale-branches-review.css',
})
export class StaleBranchesReview {
  protected readonly selection = inject(StaleBranchesSelection);
  protected readonly summary = this.selection.summary;
  /** Whether the user accepted to lose commits found nowhere else. */
  readonly acknowledged = model(false);

  protected names(branches: ProjectBranch[]): string {
    return branches.map(({ branch }) => branchLabel(branch)).join(', ');
  }
}

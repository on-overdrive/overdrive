import { Component, inject, signal } from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { NO_FILTER } from '../stale-branches';
import { StaleBranchesReview } from '../stale-branches-review/stale-branches-review';
import { StaleBranchesSelection } from '../stale-branches-selection';
import { StaleBranchesStore } from '../stale-branches-store';
import { StaleBranchesFilters } from '../stale-branches-filters/stale-branches-filters';
import { StaleBranchesProject } from '../stale-branches-project/stale-branches-project';

/**
 * Helps clean up the branches without a commit for a while. Only merged
 * branches are ticked at first; any other selection goes through a review
 * that says what would be lost, and a deletion can be undone right after.
 */
@Component({
  selector: 'app-stale-branches-dialog',
  imports: [
    TranslatePipe,
    DialogFrame,
    Icon,
    StaleBranchesFilters,
    StaleBranchesProject,
    StaleBranchesReview,
  ],
  providers: [StaleBranchesSelection],
  templateUrl: './stale-branches-dialog.html',
  styleUrl: './stale-branches-dialog.css',
})
export class StaleBranchesDialog {
  protected readonly store = inject(StaleBranchesStore);
  protected readonly selection = inject(StaleBranchesSelection);
  private readonly confirmations = inject(ConfirmationStore);

  protected readonly noFilter = NO_FILTER;
  protected readonly step = signal<'choose' | 'review'>('choose');
  protected readonly acknowledged = signal(false);

  /** Merged local branches go at once; anything else is reviewed first. */
  protected async next(): Promise<void> {
    if (this.selection.reviewNeeded()) {
      this.acknowledged.set(false);
      this.step.set('review');
      return;
    }
    await this.deleteSelected();
  }

  protected async deleteSelected(): Promise<void> {
    await this.store.delete(this.selection.selected());
    this.step.set('choose');
    this.selection.reset();
    if (this.store.count() === 0) {
      this.store.close();
    }
  }

  /** Does nothing under the question of a failed hook: Escape, which reaches both, answers it alone. */
  protected close(): void {
    if (this.confirmations.pending()) {
      return;
    }
    this.step.set('choose');
    this.selection.reset();
    this.store.close();
  }
}

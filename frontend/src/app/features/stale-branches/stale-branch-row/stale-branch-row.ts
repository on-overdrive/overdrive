import { Component, computed, inject, input } from '@angular/core';
import type { StaleBranch } from '@backend/features/sourcecontrol';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { timeSince } from '@shared/time-since';
import { branchLabel, copiesRisk, latestCopy, type BranchCopies } from '../stale-branches';
import { StaleBranchesSelection } from '../stale-branches-selection';
import { StaleBranchesStore } from '../stale-branches-store';

/**
 * A stale branch with all its copies, local and on remotes: its box ticks
 * them all, and the chip of each copy ticks that copy alone.
 */
@Component({
  selector: 'app-stale-branch-row',
  imports: [TranslatePipe, Icon],
  host: { '[class.selected]': 'someSelected() || allSelected()' },
  templateUrl: './stale-branch-row.html',
  styleUrl: './stale-branch-row.css',
})
export class StaleBranchRow {
  readonly projectId = input.required<string>();
  readonly group = input.required<BranchCopies>();

  protected readonly store = inject(StaleBranchesStore);
  protected readonly selection = inject(StaleBranchesSelection);
  private readonly i18n = inject(I18nStore);
  protected readonly label = branchLabel;

  protected readonly risk = computed(() => copiesRisk(this.group()));
  protected readonly latest = computed(() => latestCopy(this.group()));
  protected readonly since = computed(() =>
    timeSince(this.latest().lastCommitAt, this.i18n.language()),
  );
  private readonly selectedCount = computed(
    () =>
      this.group().copies.filter((copy) => this.selection.isSelected(this.projectId(), copy))
        .length,
  );
  protected readonly allSelected = computed(
    () => this.selectedCount() === this.group().copies.length,
  );
  protected readonly someSelected = computed(() => this.selectedCount() > 0 && !this.allSelected());
  protected readonly onlyCopyHint = computed(() =>
    this.group().copies.some((copy) => copy.onlyHere)
      ? 'Not merged, and no other branch has its commits'
      : 'Not merged: deleting every copy loses its commits',
  );

  protected selectAll(selected: boolean): void {
    this.selection.select(this.projectId(), this.group().copies, selected);
  }

  protected toggle(copy: StaleBranch): void {
    this.selection.select(
      this.projectId(),
      [copy],
      !this.selection.isSelected(this.projectId(), copy),
    );
  }

  protected keep(): void {
    for (const copy of this.group().copies) {
      this.store.keep(this.projectId(), copy);
    }
  }
}

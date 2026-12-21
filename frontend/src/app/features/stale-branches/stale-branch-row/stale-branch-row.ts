import { Component, computed, inject, input, output } from '@angular/core';
import type { StaleBranch } from '@backend/features/sourcecontrol';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { timeSince } from '@shared/time-since';
import { branchLabel, riskOf } from '../stale-branches';

/** A branch offered for deletion: its box, what it holds, and a way to always keep it. */
@Component({
  selector: 'li[appStaleBranchRow]',
  imports: [TranslatePipe, Icon],
  host: { '[class.selected]': 'selected()' },
  templateUrl: './stale-branch-row.html',
  styleUrl: './stale-branch-row.css',
})
export class StaleBranchRow {
  readonly branch = input.required<StaleBranch>();
  readonly selected = input(false);
  readonly disabled = input(false);
  /** The box was ticked or unticked. */
  readonly toggled = output<boolean>();
  /** The branch is never to be offered again. */
  readonly kept = output();

  private readonly i18n = inject(I18nStore);
  protected readonly label = computed(() => branchLabel(this.branch()));
  protected readonly risk = computed(() => riskOf(this.branch()));
  protected readonly since = computed(() =>
    timeSince(this.branch().lastCommitAt, this.i18n.language()),
  );
}

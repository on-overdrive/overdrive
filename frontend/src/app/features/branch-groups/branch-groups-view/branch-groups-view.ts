import { Component, computed, inject } from '@angular/core';
import { BranchGroupsStore } from '@core/workspace/branch-groups-store';
import { EmptyState } from '@shared/empty-state/empty-state';
import { BranchGroupCard } from '../branch-group-card/branch-group-card';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The sidebar by change: each branch with its workspace in every project. */
@Component({
  selector: 'app-branch-groups-view',
  imports: [TranslatePipe, BranchGroupCard, EmptyState],
  templateUrl: './branch-groups-view.html',
  styles: `
    :host {
      display: block;
    }
    .section {
      display: block;
      margin: var(--space-4) var(--space-6) var(--space-3);
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
      font-weight: 500;
    }
  `,
})
export class BranchGroupsView {
  protected readonly groups = inject(BranchGroupsStore);
  protected readonly acrossProjects = computed(() =>
    this.groups.groups().filter((group) => group.projectCount > 1),
  );
  protected readonly singleProject = computed(() =>
    this.groups.groups().filter((group) => group.projectCount === 1),
  );
}

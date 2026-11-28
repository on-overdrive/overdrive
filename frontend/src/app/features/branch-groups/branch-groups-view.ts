import { Component, computed, inject } from '@angular/core';
import { BranchGroupsStore } from '@core/workspace/branch-groups-store';
import { EmptyState } from '@shared/empty-state';
import { BranchGroupCard } from './branch-group-card';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The sidebar by change: each branch with its workspace in every project. */
@Component({
  selector: 'app-branch-groups-view',
  imports: [TranslatePipe, BranchGroupCard, EmptyState],
  template: `
    @if (acrossProjects().length > 0) {
      <span class="section">{{ 'Across projects' | t }}</span>
      @for (group of acrossProjects(); track group.branch) {
        <app-branch-group-card [group]="group" />
      }
    }
    @if (singleProject().length > 0) {
      <span class="section">{{ 'One project' | t }}</span>
      @for (group of singleProject(); track group.branch) {
        <app-branch-group-card [group]="group" />
      }
    }
    @if (groups.groups().length === 0) {
      <app-empty-state
        icon="branch"
        title="No feature branch yet"
        description="Branches show here with their workspace in each project. Give the same branch name to a change spanning several projects to see it as one."
      />
    }
  `,
  styles: `
    :host {
      display: block;
    }
    .section {
      display: block;
      margin: var(--space-4) var(--space-6) var(--space-3);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 600;
      letter-spacing: 0.06em;
      text-transform: uppercase;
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

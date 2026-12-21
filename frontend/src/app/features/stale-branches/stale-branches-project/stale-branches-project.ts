import { Component, computed, inject, input } from '@angular/core';
import type { StaleBranch } from '@backend/features/sourcecontrol';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import { StaleBranchRow } from '../stale-branch-row/stale-branch-row';
import { groupCopies } from '../stale-branches';
import { StaleBranchesSelection } from '../stale-branches-selection';
import { StaleBranchesStore } from '../stale-branches-store';

/**
 * The stale branches of one project, under a header that stays in view while
 * they scroll: it folds them, ticks them all and counts the ticked ones.
 */
@Component({
  selector: 'app-stale-branches-project',
  imports: [TranslatePipe, Icon, ProjectAvatar, StaleBranchRow],
  templateUrl: './stale-branches-project.html',
  styleUrl: './stale-branches-project.css',
})
export class StaleBranchesProject {
  readonly projectId = input.required<string>();
  /** The branches of the project the filter lets through. */
  readonly branches = input.required<StaleBranch[]>();

  protected readonly store = inject(StaleBranchesStore);
  protected readonly selection = inject(StaleBranchesSelection);
  private readonly projects = inject(ProjectsStore);

  protected readonly project = computed(() => this.projects.find(this.projectId()));
  protected readonly name = computed(() => this.project()?.name ?? '');
  protected readonly groups = computed(() => groupCopies(this.branches()));
  protected readonly folded = computed(() => this.selection.folded().has(this.projectId()));
  protected readonly selectedCount = computed(
    () =>
      this.branches().filter((branch) => this.selection.isSelected(this.projectId(), branch))
        .length,
  );
}

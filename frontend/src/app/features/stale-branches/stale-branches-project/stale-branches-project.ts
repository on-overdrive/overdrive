import { Component, inject, input } from '@angular/core';
import { ProjectsStore } from '@core/workspace/projects-store';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import type { BranchSelection } from '../branch-selection';
import { branchLabel, type ProjectStaleBranches } from '../stale-branches';
import { StaleBranchRow } from '../stale-branch-row/stale-branch-row';
import { StaleBranchesStore } from '../stale-branches-store';

/** The old branches of one project, under a box that ticks them all. */
@Component({
  selector: 'app-stale-branches-project',
  imports: [ProjectAvatar, StaleBranchRow],
  templateUrl: './stale-branches-project.html',
  styleUrl: './stale-branches-project.css',
})
export class StaleBranchesProject {
  readonly project = input.required<ProjectStaleBranches>();
  readonly selection = input.required<BranchSelection>();
  protected readonly store = inject(StaleBranchesStore);
  protected readonly projects = inject(ProjectsStore);
  protected readonly label = branchLabel;
}

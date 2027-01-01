import { Component, computed, input } from '@angular/core';
import { TerminalRole } from '@backend/domain';
import { CodeReview } from '@features/code-review/code-review';
import { PaneHeader } from '@features/layout/pane-header/pane-header';
import { ProjectGroup } from '@features/projects/project-group/project-group';
import { PullRequestBoard } from '@features/pull-request-board/pull-request-board';
import { WorkspaceTabs } from '@features/task-view/workspace-tabs/workspace-tabs';
import type { Area } from '../tour-placement';
import { SAMPLE_PROJECT, SAMPLE_PROVIDERS, SAMPLE_TASK } from '../tour-sample-data';
import type { TourAnchor } from '../tour-steps';

/**
 * Stands in for what the tour describes while the user has none of it yet: the
 * real screens, over those of the window, reading a sample project. It cannot
 * be used, and nothing is created.
 */
@Component({
  selector: 'app-tour-sample',
  imports: [CodeReview, PaneHeader, ProjectGroup, PullRequestBoard, WorkspaceTabs],
  providers: SAMPLE_PROVIDERS,
  host: { inert: '', 'aria-hidden': 'true' },
  templateUrl: './tour-sample.html',
  styleUrl: './tour-sample.css',
})
export class TourSample {
  readonly anchor = input.required<TourAnchor>();
  /** Whether the sidebar lists no project, so the sample needs one. */
  readonly withoutProject = input(false);
  /** Where the projects are listed, and where the workspace shows. */
  readonly sidebar = input<Area>();
  readonly main = input<Area>();

  protected readonly project = SAMPLE_PROJECT;
  protected readonly task = SAMPLE_TASK;
  protected readonly agentRole = TerminalRole.TerminalRoleAgent;
  protected readonly showsProject = computed(
    () => this.anchor() === 'new-worktree' || this.withoutProject(),
  );
}

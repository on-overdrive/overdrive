import { Component, computed, input } from '@angular/core';
import { TerminalRole, type Project } from '@backend/domain';
import { PaneHeader } from '@features/layout/pane-header';
import { ProjectHeader } from '@features/projects/project-header';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import type { Area } from './tour-placement';
import type { TourAnchor } from './tour-steps';

const SAMPLE_PROJECT: Project = {
  id: 'tour-sample',
  name: 'my-shop',
  path: '',
  baseBranch: 'main',
  gitRepository: true,
  position: 0,
  pinned: false,
  hidden: false,
  avatarColor: '',
  avatarLetter: '',
  createdAt: '',
};

/**
 * Stands in for what the tour describes while the user has none of it yet: a
 * project, a terminal, changes, pull requests. It is drawn over the window and
 * cannot be used; nothing is created.
 */
@Component({
  selector: 'app-tour-sample',
  imports: [Icon, PaneHeader, ProjectHeader, TranslatePipe],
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
  protected readonly agentRole = TerminalRole.TerminalRoleAgent;
  protected readonly files = [
    { name: 'cart.ts', additions: 42, deletions: 7 },
    { name: 'cart.spec.ts', additions: 31, deletions: 0 },
    { name: 'checkout.html', additions: 6, deletions: 2 },
  ];
  protected readonly pullRequests = [
    { number: 128, title: 'feat: save the cart', passed: true },
    { number: 125, title: 'fix: round the totals', passed: false },
  ];
  protected readonly showsProject = computed(
    () => this.anchor() === 'new-worktree' || this.withoutProject(),
  );
}

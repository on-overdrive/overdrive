import { Component, computed, inject, input, output } from '@angular/core';
import { TaskStatus, type Project, type Task } from '@backend/domain';
import { AgentsStore } from '@core/workspace/agents-store';
import { Icon } from '@shared/icon/icon';
import { BranchGroupsStore } from '@core/workspace/branch-groups-store';
import { BranchGroupBadge } from '@shared/branch-group-badge/branch-group-badge';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ReviewIndicator } from '@shared/review-indicator/review-indicator';
import { TaskCardBadges } from '../task-card-badges/task-card-badges';
import { TeamLeadBadge } from '../team-lead-badge/team-lead-badge';
import { TeamsStore } from '@core/workspace/teams-store';
import { WorktreeSize } from '../worktree-size';
import { TaskCardItemsStore } from '../task-card-items-store';
import { I18nStore } from '@shared/i18n/i18n-store';

/** The project folder itself in the sidebar, named after the branch it has checked out. */
@Component({
  selector: 'app-main-workspace-item',
  imports: [Icon, BranchGroupBadge, ReviewIndicator, TaskCardBadges, TeamLeadBadge, WorktreeSize],
  templateUrl: './main-workspace-item.html',
  styleUrl: './main-workspace-item.css',
})
export class MainWorkspaceItem {
  readonly task = input.required<Task>();
  readonly project = input.required<Project>();
  readonly selected = input(false);
  readonly chosen = output<void>();
  private readonly agents = inject(AgentsStore);
  private readonly i18n = inject(I18nStore);
  protected readonly items = inject(TaskCardItemsStore);
  protected readonly groups = inject(BranchGroupsStore);
  protected readonly reviews = inject(ReviewsStore);
  private readonly teams = inject(TeamsStore);
  /** The tasks its agents lead. */
  protected readonly members = computed(() => this.teams.membersOf(this.task()));
  protected readonly group = computed(() => this.groups.linkedGroupOf(this.task()));
  protected readonly otherProjects = computed(() =>
    (this.group()?.members ?? [])
      .filter((member) => member.task.id !== this.task().id)
      .map((member) => member.project.name),
  );
  /**
   * A folder without an agent of its own still shows the status of an agent
   * the user started by hand in one of its shells.
   */
  protected readonly showsStatus = computed(
    () =>
      !!this.task().providerIdentifier ||
      (!!this.task().status && this.task().status !== TaskStatus.TaskStatusIdle),
  );
  /** The branch is the title; the detail says it is the project folder itself. */
  protected readonly detail = computed(() => {
    const provider = this.task().providerIdentifier;
    return [
      this.items.isShown('branch') ? this.i18n.t('Project folder') : '',
      provider && this.items.isShown('agent') ? this.agents.displayName(provider) : '',
    ]
      .filter((part) => part)
      .join(' · ');
  });
}

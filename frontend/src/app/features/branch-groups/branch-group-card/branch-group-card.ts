import { Component, computed, inject, input } from '@angular/core';
import type { Task } from '@backend/domain';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { BranchGroupsStore } from '@core/workspace/branch-groups-store';
import type { BranchGroup, BranchMember } from '@core/workspace/branch-groups';
import { SelectionStore } from '@core/workspace/selection-store';
import { ProjectRunStore } from '@features/project-run/project-run-store';
import { branchFoldKey, CollapsedProjectsStore } from '@features/projects/collapsed-projects-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { issueKeyOf } from '@features/tasks/branch-naming';
import { taskStatusLabel } from '@features/tasks/task-status-label';
import { LedByLabel } from '@features/tasks/led-by-label/led-by-label';
import { TeamLeadBadge } from '@features/tasks/team-lead-badge/team-lead-badge';
import { TeamsStore } from '@core/workspace/teams-store';
import { Icon } from '@shared/icon/icon';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import { ReviewIndicator } from '@shared/review-indicator/review-indicator';
import { StatusDot } from '@shared/status-dot/status-dot';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** One change: a branch and its workspace in each project. */
@Component({
  selector: 'app-branch-group-card',
  imports: [
    TranslatePipe,
    Icon,
    ProjectAvatar,
    StatusDot,
    ReviewIndicator,
    TeamLeadBadge,
    LedByLabel,
  ],
  host: { '[style.--group-color]': 'color()' },
  templateUrl: './branch-group-card.html',
  styleUrl: './branch-group-card.css',
})
export class BranchGroupCard {
  readonly group = input.required<BranchGroup>();

  protected readonly selection = inject(SelectionStore);
  protected readonly teams = inject(TeamsStore);
  private readonly groups = inject(BranchGroupsStore);
  private readonly agentStatuses = inject(AgentStatusesStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly actions = inject(WorkspaceActions);
  protected readonly reviews = inject(ReviewsStore);
  protected readonly projectRuns = inject(ProjectRunStore);
  /** Whether a workspace of the change runs its project, shown on the folded card. */
  protected readonly anyRunning = computed(() =>
    this.group().members.some((member) => this.projectRuns.running(member.task.id)),
  );
  protected readonly folds = inject(CollapsedProjectsStore);
  protected readonly foldKey = computed(() => branchFoldKey(this.group().branch));
  protected readonly expanded = computed(() => this.folds.isExpanded(this.foldKey()));
  protected readonly color = computed(() => this.groups.colorOf(this.group().branch));
  protected readonly issueKey = computed(() => {
    const group = this.group();
    return issueKeyOf(group.members[0]?.task.title ?? '', group.branch);
  });

  protected statusOf(task: Task): string {
    return taskStatusLabel(task.status);
  }

  /** The workspace in its project: the folder itself, or the title of the worktree. */
  protected detailOf(task: Task): string {
    const where = task.kind === 'main' ? 'Project folder' : task.title;
    return `${where} · ${taskStatusLabel(task.status)}`;
  }

  protected openMenu(event: MouseEvent, member: BranchMember): void {
    this.contextMenu.openAt(event, this.actions.menuFor(member.project, member.task));
  }
}

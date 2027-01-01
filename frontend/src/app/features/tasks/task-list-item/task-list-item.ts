import { Component, computed, inject, input, output, signal } from '@angular/core';
import { TaskStatus, type Task } from '@backend/domain';
import { AgentsStore } from '@core/workspace/agents-store';
import { BranchGroupsStore } from '@core/workspace/branch-groups-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { BranchGroupBadge } from '@shared/branch-group-badge/branch-group-badge';
import { ReviewIndicator } from '@shared/review-indicator/review-indicator';
import { StatusDot } from '@shared/status-dot/status-dot';
import { taskStatusLabel } from '../task-status-label';
import { TaskCardBadges } from '../task-card-badges/task-card-badges';
import { LedByLabel } from '../led-by-label/led-by-label';
import { TeamLeadBadge } from '../team-lead-badge/team-lead-badge';
import { TeamsStore } from '@core/workspace/teams-store';
import { WorktreeSize } from '../worktree-size';
import { TaskCardItemsStore } from '../task-card-items-store';
import { Autofocus } from '@shared/autofocus';
import { StaleWorktreeBadge } from '@features/stale-worktrees/stale-worktree-badge/stale-worktree-badge';
import { StaleWorktreesStore } from '@features/stale-worktrees/stale-worktrees-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** A task in the sidebar: title, branch, agent and, on the right, status. A double click renames it. */
@Component({
  selector: 'app-task-list-item',
  imports: [
    TranslatePipe,
    StatusDot,
    Autofocus,
    BranchGroupBadge,
    ReviewIndicator,
    TaskCardBadges,
    TeamLeadBadge,
    LedByLabel,
    StaleWorktreeBadge,
    WorktreeSize,
  ],
  templateUrl: './task-list-item.html',
  styleUrl: './task-list-item.css',
})
export class TaskListItem {
  readonly task = input.required<Task>();
  readonly selected = input(false);
  readonly chosen = output<void>();
  readonly renamed = output<string>();
  protected readonly editing = signal(false);
  protected readonly agents = inject(AgentsStore);
  protected readonly groups = inject(BranchGroupsStore);
  protected readonly reviews = inject(ReviewsStore);
  protected readonly items = inject(TaskCardItemsStore);
  protected readonly staleWorktrees = inject(StaleWorktreesStore);
  /** The line under the title, without what the user hid; nothing when all is. */
  protected readonly details = computed(() => {
    const branch = this.items.isShown('branch') ? this.task().branch || this.statusLabel() : '';
    const agent = this.items.isShown('agent')
      ? this.agents.displayName(this.task().providerIdentifier)
      : '';
    return branch || agent ? { branch, agent } : undefined;
  });
  protected readonly group = computed(() => this.groups.linkedGroupOf(this.task()));
  private readonly teams = inject(TeamsStore);
  /** The tasks its agents lead, and the task that leads it. */
  protected readonly members = computed(() => this.teams.membersOf(this.task()));
  protected readonly lead = computed(() => this.teams.leadOf(this.task()));
  protected readonly otherProjects = computed(() =>
    (this.group()?.members ?? [])
      .filter((member) => member.task.id !== this.task().id)
      .map((member) => member.project.name),
  );
  protected readonly statusLabel = computed(() => taskStatusLabel(this.task().status));
  protected readonly needsAttention = computed(() =>
    [TaskStatus.TaskStatusWaitingForInput, TaskStatus.TaskStatusCompleted].includes(
      this.task().status,
    ),
  );

  protected commit(value: string): void {
    if (!this.editing()) {
      return;
    }
    this.editing.set(false);
    const trimmed = value.trim();
    if (trimmed && trimmed !== this.task().title) {
      this.renamed.emit(trimmed);
    }
  }
}

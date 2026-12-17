import { Component, computed, inject, input, output, signal } from '@angular/core';
import { TaskStatus, type Task } from '@backend/domain';
import { AgentsStore } from '@core/workspace/agents-store';
import { BranchGroupsStore } from '@core/workspace/branch-groups-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { BranchGroupBadge } from '@shared/branch-group-badge';
import { ReviewIndicator } from '@shared/review-indicator';
import { StatusDot } from '@shared/status-dot';
import { taskStatusLabel } from './task-status-label';
import { TaskCardBadges } from './task-card-badges';
import { LedByLabel } from './led-by-label';
import { TeamLeadBadge } from './team-lead-badge';
import { TeamsStore } from '@core/workspace/teams-store';
import { TaskCardItemsStore } from './task-card-items-store';
import { Autofocus } from '@shared/autofocus';
import { StaleWorktreeBadge } from '@features/stale-worktrees/stale-worktree-badge';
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
  ],
  template: `
    @if (editing()) {
      <div class="row">
        <input
          class="text-input"
          [attr.aria-label]="'Task title' | t"
          autofocus
          [value]="task().title"
          (keydown.enter)="commit($any($event.target).value)"
          (keydown.escape)="editing.set(false)"
          (blur)="commit($any($event.target).value)"
        />
        <app-status-dot [status]="task().status" [label]="statusLabel()" />
      </div>
    } @else {
      <button
        type="button"
        class="row"
        [title]="'Double click to rename' | t"
        [class.selected]="selected()"
        [class.attention]="needsAttention()"
        (click)="chosen.emit()"
        (dblclick)="editing.set(true)"
      >
        <span class="text">
          <span class="title-line">
            <span class="title">{{ task().title }}</span>
            @if (staleWorktrees.isStale(task().id)) {
              <app-stale-worktree-badge />
            }
            @if (items.isShown('linkedProjects') && group(); as group) {
              <app-branch-group-badge
                [color]="groups.colorOf(group.branch)"
                [projectCount]="group.projectCount"
                [otherProjects]="otherProjects()"
              />
            }
            @if (items.isShown('team') && members().length > 0) {
              <app-team-lead-badge [task]="task()" [members]="members()" />
            }
            @if (items.isShown('team') && lead(); as lead) {
              <app-led-by-label [lead]="lead" [task]="task()" />
            }
          </span>
          @if (details() || items.isShown('review')) {
            <span class="details-line">
              @if (details(); as details) {
                <span class="details">
                  @if (details.branch) {
                    <span class="monospace">{{ details.branch }}</span>
                  }
                  @if (details.branch && details.agent) {
                    ·
                  }
                  {{ details.agent }}
                </span>
              }
              @if (items.isShown('review')) {
                <app-review-indicator [review]="reviews.reviewOf(task().id)" />
              }
            </span>
          }
        </span>
        <app-task-card-badges [task]="task()" />
      </button>
    }
  `,
  styles: `
    .row {
      display: flex;
      align-items: flex-start;
      gap: var(--space-4);
      width: 100%;
      padding: var(--space-3) var(--space-6) var(--space-3) var(--space-4);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text);
      text-align: left;
      cursor: pointer;
    }
    button:hover {
      background: var(--color-hover);
    }
    button.selected {
      background: var(--color-selection);
    }
    app-status-dot {
      align-self: center;
    }
    input {
      flex: 1;
      min-width: 0;
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      min-width: 0;
    }
    .title-line {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      min-width: 0;
    }
    .details-line {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      min-width: 0;
    }
    .title,
    .details {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .title {
      color: var(--color-text-strong);
    }
    .attention .title {
      font-weight: 600;
    }
    .details {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
  `,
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

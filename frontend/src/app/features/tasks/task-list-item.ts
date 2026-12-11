import { Component, computed, inject, input, output, signal } from '@angular/core';
import { TaskStatus, type Task } from '@backend/domain';
import { AgentsStore } from '@core/workspace/agents-store';
import { BranchGroupsStore } from '@core/workspace/branch-groups-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { SubagentsStore } from '@core/workspace/subagents-store';
import { BackgroundShellsStore } from '@core/workspace/background-shells-store';
import { BackgroundShellsBadge } from '@shared/background-shells-badge';
import { ProjectRunStore } from '@features/project-run/project-run-store';
import { Icon } from '@shared/icon';
import { BranchGroupBadge } from '@shared/branch-group-badge';
import { ReviewIndicator } from '@shared/review-indicator';
import { StatusDot } from '@shared/status-dot';
import { taskStatusLabel } from './task-status-label';
import { PromptCacheIndicator } from './prompt-cache-indicator';
import { Autofocus } from '@shared/autofocus';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** A task in the sidebar: title, branch, agent and, on the right, status. A double click renames it. */
@Component({
  selector: 'app-task-list-item',
  imports: [
    BackgroundShellsBadge,
    TranslatePipe,
    Icon,
    StatusDot,
    Autofocus,
    BranchGroupBadge,
    ReviewIndicator,
    PromptCacheIndicator,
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
            @if (group(); as group) {
              <app-branch-group-badge
                [color]="groups.colorOf(group.branch)"
                [projectCount]="group.projectCount"
                [otherProjects]="otherProjects()"
              />
            }
          </span>
          <span class="details-line">
            <span class="details">
              <span class="monospace">{{ task().branch || statusLabel() }}</span>
              · {{ agents.displayName(task().providerIdentifier) }}
            </span>
            <app-review-indicator [review]="reviews.reviewOf(task().id)" />
          </span>
        </span>
        <app-prompt-cache-indicator [taskId]="task().id" />
        @if (projectRunning()) {
          <app-icon
            class="project-running"
            name="play"
            [size]="12"
            [title]="'The project is running' | t"
          />
        }
        @if (subagents() > 0) {
          <span
            class="subagents"
            [title]="'{count} subagents at work' | t: { count: subagents() }"
            [attr.aria-label]="'{count} subagents at work' | t: { count: subagents() }"
          >
            <app-icon name="agent" [size]="10" />{{ subagents() }}
          </span>
        }
        @if (shells().length > 0) {
          <app-background-shells-badge [shells]="shells()" />
        }
        <app-status-dot [status]="task().status" [label]="statusLabel()" />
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
    app-status-dot,
    app-prompt-cache-indicator,
    .project-running,
    .subagents,
    app-background-shells-badge {
      align-self: center;
    }
    .project-running {
      flex: none;
      color: var(--color-status-running);
      animation: pulse 1.6s ease-in-out infinite;
    }
    .subagents {
      display: inline-flex;
      flex: none;
      align-items: center;
      gap: 2px;
      min-width: 18px;
      height: 16px;
      padding: 0 var(--space-2);
      border-radius: 8px;
      background: color-mix(in srgb, var(--color-status-running) 18%, transparent);
      color: var(--color-status-running);
      font-size: var(--text-xs);
      font-variant-numeric: tabular-nums;
      font-weight: 600;
      line-height: 1;
    }
    @keyframes pulse {
      50% {
        opacity: 0.4;
      }
    }
    @media (prefers-reduced-motion: reduce) {
      .project-running {
        animation: none;
      }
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
  private readonly projectRuns = inject(ProjectRunStore);
  private readonly subagentCounts = inject(SubagentsStore);
  /** Whether the run command of the project runs in this workspace. */
  protected readonly projectRunning = computed(() => this.projectRuns.running(this.task().id));
  protected readonly subagents = computed(() => this.subagentCounts.countOf(this.task().id));
  private readonly backgroundShells = inject(BackgroundShellsStore);
  protected readonly shells = computed(() => this.backgroundShells.ofTask(this.task().id));
  protected readonly group = computed(() => this.groups.linkedGroupOf(this.task()));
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

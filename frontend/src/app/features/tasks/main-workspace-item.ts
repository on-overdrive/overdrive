import { Component, computed, inject, input, output } from '@angular/core';
import { TaskStatus, type Project, type Task } from '@backend/domain';
import { AgentsStore } from '@core/workspace/agents-store';
import { Icon } from '@shared/icon';
import { BranchGroupsStore } from '@core/workspace/branch-groups-store';
import { BranchGroupBadge } from '@shared/branch-group-badge';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ReviewIndicator } from '@shared/review-indicator';
import { StatusDot } from '@shared/status-dot';
import { taskStatusLabel } from './task-status-label';
import { PromptCacheIndicator } from './prompt-cache-indicator';
import { I18nStore } from '@shared/i18n/i18n-store';
import { BackgroundShellsStore } from '@core/workspace/background-shells-store';
import { BackgroundShellsBadge } from '@shared/background-shells-badge';

/** The project folder itself in the sidebar, named after the branch it has checked out. */
@Component({
  selector: 'app-main-workspace-item',
  imports: [
    Icon,
    StatusDot,
    BranchGroupBadge,
    ReviewIndicator,
    PromptCacheIndicator,
    BackgroundShellsBadge,
  ],
  template: `
    <button type="button" [class.selected]="selected()" (click)="chosen.emit()">
      <app-icon [name]="project().gitRepository ? 'branch' : 'folder'" [size]="14" class="icon" />
      <span class="text">
        <span class="title-line">
          <span class="title monospace">{{
            project().gitRepository ? task().branch || project().baseBranch : 'Folder'
          }}</span>
          @if (group(); as group) {
            <app-branch-group-badge
              [color]="groups.colorOf(group.branch)"
              [projectCount]="group.projectCount"
              [otherProjects]="otherProjects()"
            />
          }
        </span>
        <span class="details-line">
          <span class="details">{{ detail() }}</span>
          <app-review-indicator [review]="reviews.reviewOf(task().id)" />
        </span>
      </span>
      <app-prompt-cache-indicator [taskId]="task().id" />
      @if (shells().length > 0) {
        <app-background-shells-badge [shells]="shells()" />
      }
      @if (showsStatus()) {
        <app-status-dot [status]="task().status" [label]="statusLabel()" />
      }
    </button>
  `,
  styles: `
    button {
      display: flex;
      align-items: center;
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
    .icon {
      color: var(--color-text-muted);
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
    .title {
      overflow: hidden;
      color: var(--color-text-strong);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .details-line {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      min-width: 0;
    }
    .details {
      overflow: hidden;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  `,
})
export class MainWorkspaceItem {
  readonly task = input.required<Task>();
  readonly project = input.required<Project>();
  readonly selected = input(false);
  readonly chosen = output<void>();
  private readonly agents = inject(AgentsStore);
  private readonly i18n = inject(I18nStore);
  protected readonly groups = inject(BranchGroupsStore);
  protected readonly reviews = inject(ReviewsStore);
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
  protected readonly statusLabel = computed(() => taskStatusLabel(this.task().status));
  private readonly backgroundShells = inject(BackgroundShellsStore);
  protected readonly shells = computed(() => this.backgroundShells.ofTask(this.task().id));
  /** The branch is the title; the detail says it is the project folder itself. */
  protected readonly detail = computed(() => {
    const provider = this.task().providerIdentifier;
    const folder = this.i18n.t('Project folder');
    return provider ? `${folder} · ${this.agents.displayName(provider)}` : folder;
  });
}

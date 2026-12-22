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
import { LedByLabel } from '@features/tasks/led-by-label';
import { TeamLeadBadge } from '@features/tasks/team-lead-badge';
import { TeamsStore } from '@core/workspace/teams-store';
import { Icon } from '@shared/icon';
import { ProjectAvatar } from '@shared/project-avatar';
import { ReviewIndicator } from '@shared/review-indicator';
import { StatusDot } from '@shared/status-dot';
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
  template: `
    <button
      type="button"
      class="header"
      [attr.aria-expanded]="expanded()"
      (click)="folds.toggle(foldKey())"
    >
      <app-icon [name]="expanded() ? 'chevronDown' : 'chevronRight'" [size]="12" />
      <span class="swatch"></span>
      @if (issueKey(); as key) {
        <span class="issue">{{ key }}</span>
      }
      <span class="branch monospace" [title]="group().branch">{{ group().branch }}</span>
      @if (!expanded() && anyRunning()) {
        <app-icon
          class="project-running"
          name="play"
          [size]="12"
          [title]="'The project is running' | t"
        />
      }
      <span class="count">
        {{
          (group().projectCount > 1 ? '{count} projects' : '1 project')
            | t: { count: group().projectCount }
        }}
      </span>
    </button>
    @if (expanded()) {
      <ul>
        @for (member of group().members; track member.task.id) {
          <li>
            <button
              type="button"
              class="member"
              [class.selected]="member.task.id === selection.taskId()"
              (click)="selection.select(member.task.id)"
              (contextmenu)="openMenu($event, member)"
            >
              <app-project-avatar
                [name]="member.project.name"
                [color]="member.project.avatarColor"
                [letter]="member.project.avatarLetter"
                [size]="18"
              />
              <span class="text">
                <span class="project-line">
                  <span class="project">{{ member.project.name }}</span>
                  @if (teams.membersOf(member.task); as members) {
                    @if (members.length > 0) {
                      <app-team-lead-badge [task]="member.task" [members]="members" />
                    }
                  }
                  @if (teams.leadOf(member.task); as lead) {
                    <app-led-by-label [lead]="lead" [task]="member.task" />
                  }
                </span>
                <span class="details">{{ detailOf(member.task) }}</span>
              </span>
              @if (projectRuns.running(member.task.id)) {
                <app-icon
                  class="project-running"
                  name="play"
                  [size]="12"
                  [title]="'The project is running' | t"
                />
              }
              <app-review-indicator [review]="reviews.reviewOf(member.task.id)" />
              <app-status-dot [status]="member.task.status" [label]="statusOf(member.task)" />
            </button>
          </li>
        }
      </ul>
    }
  `,
  styles: `
    :host {
      display: block;
      margin: 0 var(--space-4) var(--space-4);
      padding-bottom: var(--space-2);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-surface);
    }
    .header {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      width: 100%;
      min-width: 0;
      height: 36px;
      padding: 0 var(--space-4);
      border: none;
      background: none;
      color: var(--color-text-strong);
      cursor: pointer;
    }
    .swatch {
      flex: none;
      width: 10px;
      height: 10px;
      border-radius: 3px;
      background: var(--group-color);
    }
    .issue {
      flex: none;
      padding: 0 var(--space-3);
      border-radius: var(--radius-sm);
      background: color-mix(in srgb, var(--group-color) 20%, transparent);
      color: var(--group-color);
      font-family: var(--font-mono);
      font-size: var(--text-xs);
      font-weight: 600;
    }
    .branch {
      flex: 1;
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      direction: rtl;
      text-align: left;
    }
    .project-running {
      flex: none;
      color: var(--color-status-running);
      animation: pulse 1.6s ease-in-out infinite;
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
    .count {
      flex: none;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    ul {
      margin: 0;
      padding: 0 var(--space-3);
      list-style: none;
    }
    .member {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      width: 100%;
      padding: var(--space-3) var(--space-4);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text);
      text-align: left;
      cursor: pointer;
    }
    .member:hover {
      background: var(--color-hover);
    }
    .member.selected {
      background: var(--color-selection);
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      min-width: 0;
    }
    .project-line {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      min-width: 0;
    }
    .project {
      color: var(--color-text-strong);
      font-size: var(--text-sm);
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

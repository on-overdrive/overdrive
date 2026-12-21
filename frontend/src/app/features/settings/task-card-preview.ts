import { Component } from '@angular/core';
import { TaskKind, TaskStatus, type Task } from '@backend/domain';
import type { Review } from '@backend/features/reviews';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { BackgroundShellsStore } from '@core/workspace/background-shells-store';
import { BranchGroupsStore } from '@core/workspace/branch-groups-store';
import { PromptCacheStore } from '@core/workspace/prompt-cache-store';
import type { AgentCache } from '@core/workspace/prompt-caches';
import { SubagentsStore } from '@core/workspace/subagents-store';
import { TeamsStore } from '@core/workspace/teams-store';
import { AgentTabsStore } from '@features/layout/agent-tabs-store';
import { ProjectRunStore } from '@features/project-run/project-run-store';
import { TaskListItem } from '@features/tasks/task-list-item';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const MINUTE = 60_000;

const SAMPLE_TASK: Task = {
  id: 'preview',
  projectId: 'preview',
  kind: TaskKind.TaskKindWorktree,
  title: 'Guest checkout',
  branch: 'feature/checkout',
  worktreePath: '/preview',
  startPoint: '',
  providerIdentifier: 'claude-code',
  contextProfileIdentifier: '',
  leadTaskId: '',
  leadTerminalId: '',
  status: TaskStatus.TaskStatusWaitingForInput,
  createdAt: '',
  updatedAt: '',
};

const SAMPLE_STATUSES: Record<string, TaskStatus> = {
  first: TaskStatus.TaskStatusWaitingForInput,
  second: TaskStatus.TaskStatusRunning,
  third: TaskStatus.TaskStatusRunning,
};

const SAMPLE_REVIEW: Review = {
  repository: { provider: 'github', host: '', owner: '', name: '', url: '' },
  account: '',
  pullRequest: {
    number: 26,
    title: '',
    state: 'open',
    url: '',
    baseBranch: 'main',
    author: '',
    mergedAt: '',
  },
  builds: [
    { provider: 'github', name: '', status: 'passing', summary: '', url: '', canRestart: false },
  ],
  canOpenPullRequest: false,
  problems: [],
};

const SAMPLE_CACHE: AgentCache = {
  taskId: SAMPLE_TASK.id,
  terminalId: 'first',
  taskTitle: SAMPLE_TASK.title,
  running: true,
  expiresAt: 42 * MINUTE,
  lifetimeMinutes: 60,
};

/**
 * A card of the sidebar with everything it can show, less what the user hid.
 * It is the real card: only the stores it reads are replaced by a sample.
 */
@Component({
  selector: 'app-task-card-preview',
  imports: [TaskListItem, TranslatePipe],
  providers: [
    { provide: ReviewsStore, useValue: { reviewOf: () => SAMPLE_REVIEW } },
    {
      provide: AgentStatusesStore,
      useValue: { load: () => Promise.resolve(), ofTask: () => SAMPLE_STATUSES },
    },
    {
      provide: AgentTabsStore,
      useValue: { load: () => Promise.resolve(), ofTask: () => Object.keys(SAMPLE_STATUSES) },
    },
    {
      provide: BackgroundShellsStore,
      useValue: { ofTask: () => [{ id: 'preview', command: 'npm run dev' }] },
    },
    { provide: SubagentsStore, useValue: { countOf: () => 3 } },
    {
      provide: TeamsStore,
      useValue: {
        membersOf: () => [],
        leadOf: () => ({ ...SAMPLE_TASK, id: 'lead' }),
        isFirstAgent: () => true,
        nameOf: () => 'api / main',
        nameFrom: () => 'main',
        goTo: () => undefined,
        openMembers: () => undefined,
      },
    },
    { provide: ProjectRunStore, useValue: { running: () => true } },
    {
      provide: PromptCacheStore,
      useValue: { now: () => 0, ofTask: () => ({ agents: [SAMPLE_CACHE], longest: SAMPLE_CACHE }) },
    },
    {
      provide: BranchGroupsStore,
      useValue: {
        linkedGroupOf: () => ({
          branch: SAMPLE_TASK.branch,
          members: [],
          projectCount: 2,
          updatedAt: 0,
        }),
        colorOf: () => 'var(--color-accent)',
      },
    },
  ],
  template: `
    <span class="label">{{ 'Preview' | t }}</span>
    <!-- Only to look at: a click or a double click would do nothing useful. -->
    <app-task-list-item inert [task]="task" />
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: var(--space-3);
      padding: var(--space-5) var(--space-6) var(--space-6);
    }
    .label {
      align-self: flex-start;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    app-task-list-item {
      box-sizing: border-box;
      width: 100%;
      max-width: 480px;
      padding: var(--space-3);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-window);
    }
  `,
})
export class TaskCardPreview {
  protected readonly task = SAMPLE_TASK;
}

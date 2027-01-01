import { Injectable, effect, signal, untracked, type Provider } from '@angular/core';
import {
  FileChangeStatus,
  LayoutNodeKind,
  TaskKind,
  TaskStatus,
  TerminalRole,
  type FileChange,
  type Project,
  type Task,
} from '@backend/domain';
import type { BoardPullRequest, PullRequestBoard } from '@backend/features/reviews';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { ReviewCommentsStore } from '@features/code-review/review-comments-store';
import { ReviewFilesStore } from '@features/code-review/review-files-store';
import { ReviewTriageStore } from '@features/code-review/review-triage-store';
import { ReviewViewedStore } from '@features/code-review/review-viewed-store';
import { SonarIssuesStore } from '@features/code-review/sonar-issues-store';
import { AgentTabsStore } from '@features/layout/agent-tabs-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { PullRequestBoardStore } from '@features/pull-request-board/pull-request-board-store';

const HOUR = 3_600_000;
const hoursAgo = (hours: number) => new Date(Date.now() - hours * HOUR).toISOString();

const PROJECT_ID = 'tour-sample';
const AGENT_PANE = 'tour-sample-agent';
const CART_FILE = 'src/cart/cart.ts';

export const SAMPLE_PROJECT: Project = {
  id: PROJECT_ID,
  name: 'my-shop',
  path: '/my-shop',
  baseBranch: 'main',
  gitRepository: true,
  position: 0,
  pinned: false,
  hidden: false,
  groupId: '',
  avatarColor: '',
  avatarLetter: '',
  claudeAccount: '',
  createdAt: '',
};

const SAMPLE_MAIN: Task = {
  id: 'tour-sample-main',
  projectId: PROJECT_ID,
  kind: TaskKind.TaskKindMain,
  title: 'main',
  branch: 'main',
  worktreePath: '/my-shop',
  startPoint: '',
  providerIdentifier: '',
  contextProfileIdentifier: '',
  leadTaskId: '',
  leadTerminalId: '',
  status: TaskStatus.TaskStatusIdle,
  createdAt: '',
  updatedAt: '',
};

export const SAMPLE_TASK: Task = {
  ...SAMPLE_MAIN,
  id: 'tour-sample-task',
  kind: TaskKind.TaskKindWorktree,
  title: 'Save the cart between visits',
  branch: 'feat/save-the-cart',
  worktreePath: '/my-shop-worktrees/save-the-cart',
  providerIdentifier: 'claude-code',
  status: TaskStatus.TaskStatusCompleted,
};

const SAMPLE_VERSIONS: Record<string, { base: string; current: string }> = {
  [CART_FILE]: {
    base: `import type { Item } from './item';

export class Cart {
  private items: Item[] = [];

  add(item: Item): void {
    this.items.push(item);
  }

  get total(): number {
    return this.items.reduce((sum, item) => sum + item.price, 0);
  }
}
`,
    current: `import type { Item } from './item';

const STORAGE_KEY = 'my-shop.cart';

export class Cart {
  private items: Item[] = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? '[]');

  add(item: Item): void {
    this.items.push(item);
    localStorage.setItem(STORAGE_KEY, JSON.stringify(this.items));
  }

  get total(): number {
    return this.items.reduce((sum, item) => sum + item.price, 0);
  }
}
`,
  },
};

const change = (
  path: string,
  status: FileChangeStatus,
  additions: number,
  deletions: number,
): FileChange => ({
  path,
  previousPath: '',
  status,
  binary: false,
  additions,
  deletions,
  hunks: [],
});

const SAMPLE_CHANGES = [
  change(CART_FILE, FileChangeStatus.FileChangeStatusModified, 4, 1),
  change('src/cart/cart.spec.ts', FileChangeStatus.FileChangeStatusAdded, 18, 0),
  change('README.md', FileChangeStatus.FileChangeStatusModified, 2, 0),
];

const pullRequest = (
  number: number,
  title: string,
  branch: string,
  fields: Partial<BoardPullRequest>,
): BoardPullRequest => ({
  repository: { provider: 'github', host: 'github.com', owner: 'acme', name: 'my-shop', url: '' },
  projectId: PROJECT_ID,
  number,
  title,
  url: `#${number}`,
  author: 'ada',
  branch,
  baseBranch: 'main',
  draft: false,
  hasConflicts: false,
  createdAt: hoursAgo(48),
  updatedAt: hoursAgo(3),
  comments: 0,
  additions: 24,
  deletions: 6,
  changedFiles: 3,
  checks: 'passing',
  checksSummary: '',
  failingChecks: [],
  checksUrl: '',
  reviewers: [],
  decision: 'waiting',
  approvals: 0,
  changesRequested: 0,
  myReview: 'none',
  myReviewOutdated: false,
  reviewedByClaude: false,
  latestFeedback: null,
  ...fields,
});

const sampleBoard = (): PullRequestBoard => ({
  accounts: [{ provider: 'github', host: 'github.com', login: 'you' }],
  authored: [pullRequest(128, 'feat: save the cart between visits', 'feat/save-the-cart', {})],
  toReview: [
    pullRequest(131, 'feat: pay with a gift card', 'feat/gift-cards', {}),
    pullRequest(125, 'fix: round the totals', 'fix/round-totals', {
      author: 'grace',
      checks: 'failing',
      updatedAt: hoursAgo(8),
      decision: 'changesRequested',
      changesRequested: 1,
      myReview: 'changesRequested',
    }),
    pullRequest(122, 'chore: update the dependencies', 'chore/dependencies', {
      author: 'linus',
      updatedAt: hoursAgo(26),
      decision: 'approved',
      approvals: 1,
      myReview: 'approved',
    }),
  ],
  problems: [],
});

/** The files of the sample, held here instead of read from a worktree. */
@Injectable()
class SampleReviewFilesStore extends ReviewFilesStore {
  constructor() {
    super();
    // After the selection the review clears when it opens.
    effect(() => untracked(() => this.select(CART_FILE)));
  }

  override want(path: string): void {
    const versions = SAMPLE_VERSIONS[path];
    if (versions) {
      this.loaded.update((loaded) => ({
        ...loaded,
        [path]: { versions: { ...versions, unreadable: false } },
      }));
    }
  }
}

/**
 * The stores the real screens read during the tour, filled with a sample. They
 * replace those of the application for the sample alone, and none of them
 * reaches the backend.
 */
export const SAMPLE_PROVIDERS: Provider[] = [
  {
    provide: ProjectsStore,
    useFactory: () => ({
      projects: signal([SAMPLE_PROJECT]),
      visible: signal([SAMPLE_PROJECT]),
      dragging: signal(undefined),
      find: (id: string) => (id === PROJECT_ID ? SAMPLE_PROJECT : undefined),
    }),
  },
  {
    provide: TasksStore,
    useFactory: () => ({
      tasks: signal([SAMPLE_MAIN, SAMPLE_TASK]),
      selectedTask: signal(SAMPLE_TASK),
      mainOf: () => SAMPLE_MAIN,
    }),
  },
  {
    provide: SelectionStore,
    useFactory: () => {
      const selection = new SelectionStore();
      selection.select(SAMPLE_TASK.id);
      return selection;
    },
  },
  {
    provide: WorktreeChangesStore,
    useFactory: () => ({
      baseBranch: signal(SAMPLE_PROJECT.baseBranch),
      defaultBaseBranch: signal(SAMPLE_PROJECT.baseBranch),
      againstBase: signal(SAMPLE_CHANGES),
      error: signal(''),
      refresh: () => undefined,
    }),
  },
  {
    provide: LayoutsStore,
    useFactory: () => ({
      layouts: signal({
        [SAMPLE_TASK.id]: {
          activeTabId: AGENT_PANE,
          tabs: [
            {
              id: AGENT_PANE,
              title: 'Claude Code',
              root: {
                kind: LayoutNodeKind.LayoutNodeKindPane,
                paneId: AGENT_PANE,
                role: TerminalRole.TerminalRoleAgent,
                providerIdentifier: SAMPLE_TASK.providerIdentifier,
              },
            },
          ],
        },
      }),
    }),
  },
  {
    provide: AgentStatusesStore,
    useFactory: () => ({
      statusOf: () => SAMPLE_TASK.status,
      ofTask: (taskId: string) =>
        taskId === SAMPLE_TASK.id ? { [AGENT_PANE]: SAMPLE_TASK.status } : {},
      load: () => undefined,
    }),
  },
  {
    provide: AgentTabsStore,
    useFactory: () => ({
      ofTask: (taskId: string) => (taskId === SAMPLE_TASK.id ? [AGENT_PANE] : []),
      load: () => undefined,
    }),
  },
  {
    provide: PullRequestBoardStore,
    useFactory: () => ({
      board: signal(sampleBoard()),
      connected: signal(true),
      loading: signal(false),
      failure: signal(''),
      readAt: signal(new Date()),
      reviewing: signal(undefined),
      opening: signal(undefined),
      open: async () => undefined,
      workspaceOf: () => undefined,
    }),
  },
  {
    provide: SonarIssuesStore,
    useFactory: () => ({ connected: signal(false), count: signal(0), target: signal('') }),
  },
  ReviewViewedStore,
  ReviewTriageStore,
  {
    provide: ReviewCommentsStore,
    useFactory: () => {
      const comments = new ReviewCommentsStore();
      comments.startDraft(CART_FILE, {
        side: 'current',
        start: 10,
        end: 10,
        text: 'localStorage.setItem(STORAGE_KEY, JSON.stringify(this.items));',
      });
      comments.addDraft('What if the storage is full?');
      return comments;
    },
  },
  { provide: ReviewFilesStore, useClass: SampleReviewFilesStore },
];

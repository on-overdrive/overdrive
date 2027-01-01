import { Injectable, computed, effect, inject, signal, untracked } from '@angular/core';
import { AgentWork, type PullRequestBoardReadEvent } from '@backend/domain';
import {
  Service as ReviewsService,
  type BoardPullRequest,
  type BoardSettings,
  type PullRequestBoard,
  type ReviewPrompt,
} from '@backend/features/reviews';
import type { WorkOptions } from '@backend/features/agents';
import { Service as WorktreesService } from '@backend/features/worktrees';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { readFailure } from '@core/runtime/failure';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { AgentsStore } from '@core/workspace/agents-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { storeCloneFolder } from '@core/workspace/clone-folder';
import { attentionCount } from './board-columns';
import { DEFAULT_REVIEW_BRIEF, REVIEW_PROMPT } from './review-instructions';
import { openExternalUrl } from '@core/runtime/external-link';

/** The agent a review starts with when it is installed. */
const PREFERRED_REVIEW_AGENT = 'claude';

const REMOTE_PREFIX = 'origin/';

/** How the user asked an agent to review a pull request. */
export interface ReviewRequest {
  providerIdentifier: string;
  /** The model and effort of this review alone; empty for those of the settings. */
  choice: WorkOptions;
  /** The brief of the review, written in the context of the task. */
  instructions: string;
  /** Whether the agent starts the review without waiting for the user. */
  startNow: boolean;
}

/**
 * The open pull requests of the accounts on GitHub, GitLab and Gitea, the ones
 * they wrote and the ones they review, with the actions of their cards. The
 * backend reads them at the interval of the settings and announces each
 * reading.
 */
@Injectable({ providedIn: 'root' })
export class PullRequestBoardStore {
  private readonly reviews = inject(ReviewsStore);
  private readonly panels = inject(PanelsStore);
  private readonly projects = inject(ProjectsStore);
  private readonly tasks = inject(TasksStore);
  private readonly agents = inject(AgentsStore);
  private readonly actions = inject(WorkspaceActions);

  /** The pull request whose project or worktree the user is asked to make before opening it. */
  readonly opening = signal<BoardPullRequest | undefined>(undefined);
  /** The pull request the user is about to review with an agent. */
  readonly reviewing = signal<BoardPullRequest | undefined>(undefined);

  readonly board = signal<PullRequestBoard | undefined>(undefined);
  readonly loading = signal(false);
  /** Why the board could not be read, such as no forge being connected. */
  readonly failure = signal('');
  readonly readAt = signal<Date | undefined>(undefined);
  /** Whether the board is on and how the backend checks it. */
  readonly settings = signal<BoardSettings>({ enabled: true, intervalMinutes: 3, notify: true });
  /** What a reviewing agent is told, as the user wrote it; empty fields keep the default. */
  readonly reviewPrompt = signal<ReviewPrompt>({ brief: '', firstInstruction: '' });

  /**
   * Whether a forge can be read: Gitea connected, or GitHub or GitLab with a
   * token, saved or lent by their command line tool once it is logged in.
   */
  readonly connected = computed(() => {
    const { github, gitlab, gitea } = this.reviews.configuration();
    return (
      github.hasToken ||
      github.cliInstalled ||
      gitlab.hasToken ||
      gitlab.cliInstalled ||
      (gitea.siteUrl !== '' && gitea.hasToken)
    );
  });

  /** Whether the board can show: a forge connected and the board turned on. */
  readonly available = computed(() => this.connected() && this.settings().enabled);

  /** Pull requests that wait for the user, on both sides. */
  readonly attention = computed(() => {
    const board = this.board();
    return board
      ? attentionCount('authored', board.authored ?? []) +
          attentionCount('toReview', board.toReview ?? [])
      : 0;
  });

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    void ReviewsService.BoardSettings().then((settings) => this.settings.set(settings));
    void ReviewsService.ReviewPrompt().then((prompt) => this.reviewPrompt.set(prompt));
    // The latest reading once a forge connects, a new one each time the board opens.
    effect(() => {
      if (this.available()) {
        const fresh = this.panels.boardOpen();
        untracked(() => void this.load(fresh));
      }
    });
    onRuntimeEvent<PullRequestBoardReadEvent>(
      'pullrequests:board-read',
      () => void this.load(false),
    );
    // Choosing a task in the sidebar shows it instead of the board.
    const selectedTaskId = inject(SelectionStore).taskId;
    effect(() => {
      selectedTaskId();
      untracked(() => this.panels.closeBoard());
    });
  }

  /** Reads the board again, or takes the latest reading of the backend. */
  async load(fresh = true): Promise<void> {
    if (this.loading()) {
      return;
    }
    this.loading.set(true);
    try {
      this.board.set(await (fresh ? ReviewsService.Board() : ReviewsService.LatestBoard()));
      this.failure.set('');
      this.readAt.set(new Date());
    } catch (error) {
      this.failure.set(readFailure(error).message);
    } finally {
      this.loading.set(false);
    }
  }

  async saveSettings(settings: BoardSettings): Promise<void> {
    const previous = this.settings();
    this.settings.set(settings);
    try {
      await ReviewsService.SetBoardSettings(settings);
    } catch (error) {
      this.settings.set(previous);
      throw error;
    }
    if (!settings.enabled) {
      this.panels.closeBoard();
      this.board.set(undefined);
      this.failure.set('');
    }
  }

  /** Saves the review prompt; a text left as the default follows the default. */
  async saveReviewPrompt(prompt: ReviewPrompt): Promise<void> {
    const saved: ReviewPrompt = {
      brief: unlessDefault(prompt.brief, DEFAULT_REVIEW_BRIEF),
      firstInstruction: unlessDefault(prompt.firstInstruction, REVIEW_PROMPT),
    };
    await ReviewsService.SetReviewPrompt(saved);
    this.reviewPrompt.set(saved);
  }

  openInBrowser(pullRequest: BoardPullRequest): void {
    void openExternalUrl(pullRequest.url);
  }

  /** Opens the page of the checks, on the failing one when there is one. */
  openChecks(pullRequest: BoardPullRequest): void {
    void openExternalUrl(pullRequest.checksUrl || pullRequest.url);
  }

  /**
   * Opens the pull request in Overdrive: the workspace of its branch when one
   * has it, else a dialog that offers to make the worktree, or to clone the
   * repository first when no project has it. Without a branch, the forge
   * shows it.
   */
  async open(pullRequest: BoardPullRequest): Promise<void> {
    if (!pullRequest.branch) {
      this.openInBrowser(pullRequest);
      return;
    }
    const existing = this.workspaceOf(pullRequest);
    if (existing) {
      this.panels.closeBoard();
      await this.actions.jumpTo(existing);
      return;
    }
    this.opening.set(pullRequest);
  }

  /** Shows the workspace of the branch, opening it in a new worktree when none has it. */
  async openBranch(pullRequest: BoardPullRequest): Promise<void> {
    const existing = this.workspaceOf(pullRequest);
    if (existing) {
      this.panels.closeBoard();
      await this.actions.jumpTo(existing);
      return;
    }
    await this.tasks.create({
      projectId: pullRequest.projectId,
      title: pullRequest.branch,
      providerIdentifier: this.agents.defaultProvider(),
      contextProfileIdentifier: '',
      startPoint: { kind: 'existingBranch', value: await this.startBranch(pullRequest) },
      branchName: '',
      notes: '',
      issueDescription: '',
      pinnedFiles: [],
      withoutAgent: true,
      prompt: '',
    });
    this.opening.set(undefined);
    this.panels.closeBoard();
  }

  /** Clones the repository of the pull request, then opens its branch in a worktree. */
  async cloneAndOpen(
    pullRequest: BoardPullRequest,
    url: string,
    parentFolder: string,
  ): Promise<void> {
    const project = await this.projects.clone(url, parentFolder);
    storeCloneFolder(parentFolder);
    await this.openBranch(this.assignProject(pullRequest, project.id));
  }

  /** Adds a clone the user already has as a project, then opens the branch in a worktree. */
  async addAndOpen(pullRequest: BoardPullRequest, folder: string): Promise<void> {
    const project = await this.projects.add(folder);
    await this.openBranch(this.assignProject(pullRequest, project.id));
  }

  /** The address to clone the repository of a pull request from. */
  cloneAddressOf(pullRequest: BoardPullRequest): string {
    const { url, host, owner, name } = pullRequest.repository;
    if (url) {
      return url;
    }
    return host ? `https://${host}/${owner}/${name}` : '';
  }

  /**
   * Ties the pull requests of the repository to the project, as the next
   * reading would, and returns the pull request tied to it.
   */
  private assignProject(pullRequest: BoardPullRequest, projectId: string): BoardPullRequest {
    const sameRepository = (pull: BoardPullRequest) =>
      pull.repository.host === pullRequest.repository.host &&
      pull.repository.owner === pullRequest.repository.owner &&
      pull.repository.name === pullRequest.repository.name;
    const tie = (pulls: BoardPullRequest[] | null | undefined) =>
      (pulls ?? []).map((pull) => (sameRepository(pull) ? { ...pull, projectId } : pull));
    this.board.update((board) =>
      board ? { ...board, authored: tie(board.authored), toReview: tie(board.toReview) } : board,
    );
    return { ...pullRequest, projectId };
  }

  /**
   * Opens a workspace on the pull request with an agent briefed to review
   * it; the agent starts the review at once when asked to, else it waits for
   * the user. A branch already open in a workspace is reviewed from its
   * pushed state, on a branch of its own.
   */
  async reviewWithAgent(pullRequest: BoardPullRequest, review: ReviewRequest): Promise<void> {
    const openElsewhere = this.workspaceOf(pullRequest) !== undefined;
    await this.tasks.create({
      projectId: pullRequest.projectId,
      title: `Review #${pullRequest.number} ${pullRequest.title}`,
      providerIdentifier: review.providerIdentifier,
      contextProfileIdentifier: '',
      startPoint: openElsewhere
        ? { kind: 'revision', value: REMOTE_PREFIX + pullRequest.branch }
        : { kind: 'existingBranch', value: await this.startBranch(pullRequest) },
      branchName: openElsewhere ? `review/pr-${pullRequest.number}` : '',
      notes: review.instructions,
      issueDescription: '',
      pinnedFiles: [],
      withoutAgent: false,
      work: AgentWork.AgentWorkReview,
      model: review.choice.model,
      effort: review.choice.effort,
      prompt: review.startNow ? this.reviewPrompt().firstInstruction.trim() || REVIEW_PROMPT : '',
    });
    this.reviewing.set(undefined);
    this.panels.closeBoard();
  }

  /** The agent a review starts with: Claude when it is usable, else the default one. */
  reviewAgent(): string {
    const preferred = this.agents
      .usable()
      .find((provider) => provider.identifier.includes(PREFERRED_REVIEW_AGENT));
    return preferred?.identifier ?? this.agents.defaultProvider();
  }

  /** The workspace already open on the branch of the pull request, if any. */
  workspaceOf(pullRequest: BoardPullRequest) {
    return this.tasks
      .tasks()
      .find(
        (task) => task.projectId === pullRequest.projectId && task.branch === pullRequest.branch,
      );
  }

  /** The local branch when it exists, else the remote one, tracked by a new local branch. */
  private async startBranch(pullRequest: BoardPullRequest): Promise<string> {
    const path = this.projects.find(pullRequest.projectId)?.path ?? '';
    const branches = path ? ((await WorktreesService.Branches(path)) ?? []) : [];
    const local = branches.some((branch) => !branch.remote && branch.name === pullRequest.branch);
    return local ? pullRequest.branch : REMOTE_PREFIX + pullRequest.branch;
  }
}

/** The text, or nothing when it is the default one. */
function unlessDefault(text: string, defaultText: string): string {
  return text.trim() === defaultText.trim() ? '' : text;
}

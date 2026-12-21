import { Injectable, computed, effect, inject, signal, untracked } from '@angular/core';
import { Browser } from '@wailsio/runtime';
import type { BuildFinishedEvent, Task } from '@backend/domain';
import {
  Service as ReviewsService,
  type AccountRequest,
  type CommitIdentity,
  type Configuration,
  type ConnectionRequest,
  type GitAccount,
  type GitSettingChange,
  type ProjectAccount,
  type PullRequest,
  type PullRequestRequest,
  type Review,
} from '@backend/features/reviews';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { I18nStore } from '@shared/i18n/i18n-store';

/** A service Overdrive reads pull requests or builds from. */
export type ReviewService = 'github' | 'gitlab' | 'gitea' | 'jenkins' | 'sonar';

/** A server hosting repositories, where the user may have several accounts. */
export type GitServer = Extract<ReviewService, 'github' | 'gitlab' | 'gitea'>;

/** The account the command line tool of a server lends, as the backend names it. */
export const COMMAND_LINE_ACCOUNTS: Partial<Record<GitServer, string>> = {
  github: 'github.cli',
  gitlab: 'gitlab.cli',
};

/** Pause between two readings of every branch, to stay far from rate limits. */
const REFRESH_INTERVAL_MILLISECONDS = 120_000;

/** What a toast says of a build that ended, by its state. */
const BUILD_RESULT_MESSAGES: Record<string, string> = {
  passing: 'Build of {task} passed',
  failing: 'Build of {task} failed',
  unstable: 'Build of {task} is unstable',
  aborted: 'Build of {task} was aborted',
};

/** What a toast says of a quality gate that turned, by its state. */
const GATE_RESULT_MESSAGES: Record<string, string> = {
  passing: 'Quality gate of {task} passed',
  failing: 'Quality gate of {task} failed',
  unstable: 'Quality gate of {task} passed with warnings',
};

/** Branches read at the same time, so a long list does not flood a server. */
const PARALLEL_READINGS = 3;

const EMPTY_CONFIGURATION: Configuration = {
  accounts: [],
  commandLineTools: { github: false, gitlab: false },
  jenkins: {
    siteUrl: '',
    user: '',
    hasToken: false,
    jobs: {},
    disabled: {},
    detected: { siteUrl: '', user: '', hasToken: false },
  },
  sonar: { siteUrl: '', hasToken: false, projects: {}, detected: {} },
};

/**
 * Where the branch of each task stands on GitHub, GitLab, Gitea, Jenkins and
 * Sonar: its pull request, its builds and its quality gate, read again every few minutes and after each action.
 */
@Injectable({ providedIn: 'root' })
export class ReviewsStore {
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  readonly configuration = signal<Configuration>(EMPTY_CONFIGURATION);
  /** The latest review of each task, by task ID. */
  readonly reviews = signal<Record<string, Review>>({});
  /** The branch each review was read for, to read a renamed branch again. */
  private readonly readBranches = new Map<string, string>();
  /** Tasks whose review is being read. */
  readonly loading = signal<ReadonlySet<string>>(new Set());

  /** Tasks with a branch, in the projects of the sidebar. */
  private readonly readableTasks = computed(
    () => {
      const visible = new Set(this.projects.visible().map((project) => project.id));
      return this.tasks.tasks().filter((task) => task.branch !== '' && visible.has(task.projectId));
    },
    { equal: (left, right) => keyOf(left) === keyOf(right) },
  );

  /** Whether an account can read a server: one with a token, or the login of a command line tool. */
  readonly anyAccount = computed(() => {
    const { accounts, commandLineTools } = this.configuration();
    return (
      commandLineTools.github ||
      commandLineTools.gitlab ||
      (accounts ?? []).some((account) => account.hasToken)
    );
  });

  /** Whether any service can tell something, so the branches are worth reading. */
  readonly anyConnected = computed(() => {
    const { jenkins, sonar } = this.configuration();
    return this.anyAccount() || (jenkins.siteUrl !== '' && jenkins.hasToken) || sonar.hasToken;
  });

  constructor() {
    void this.refreshConfiguration();
    if (!inDesktopHost()) {
      return;
    }
    onRuntimeEvent<BuildFinishedEvent>('build:finished', (event) => this.announceBuild(event));
    // The task on screen is read as soon as it is chosen.
    const selected = computed(() => {
      const task = this.tasks.selectedTask();
      return task ? `${task.id}\n${task.branch}` : '';
    });
    effect(() => {
      // Even unconnected, it tells whether the branch has a remote to follow.
      if (selected() !== '') {
        untracked(() => {
          const task = this.tasks.selectedTask();
          if (task) {
            void this.load(task);
          }
        });
      }
    });
    // New branches are read at once, and every branch once a service connects.
    effect(() => {
      const tasks = this.readableTasks();
      if (this.anyConnected()) {
        untracked(() => {
          void this.loadEach(
            tasks.filter((task) => this.readBranches.get(task.id) !== task.branch),
          );
        });
      }
    });
    setInterval(() => {
      if (!document.hidden && this.anyConnected()) {
        void this.loadEach(this.readableTasks());
      }
    }, REFRESH_INTERVAL_MILLISECONDS);
  }

  reviewOf(taskId: string): Review | undefined {
    return this.reviews()[taskId];
  }

  async refreshConfiguration(): Promise<void> {
    if (inDesktopHost()) {
      this.configuration.set(await ReviewsService.Configuration());
    }
  }

  async save(request: ConnectionRequest): Promise<void> {
    await ReviewsService.Save(request);
    await this.refreshConfiguration();
    void this.loadEach(this.readableTasks());
  }

  async disconnect(service: ReviewService): Promise<void> {
    await ReviewsService.Disconnect(service);
    await this.refreshConfiguration();
    void this.loadEach(this.readableTasks());
  }

  /** The saved accounts of a server. */
  accountsOf(server: GitServer): GitAccount[] {
    return (this.configuration().accounts ?? []).filter((account) => account.provider === server);
  }

  /** Whether the command line tool of a server is installed, to lend its login. */
  lendsLogin(server: GitServer): boolean {
    const { github, gitlab } = this.configuration().commandLineTools;
    return (server === 'github' && github) || (server === 'gitlab' && gitlab);
  }

  /** Adds an account, or changes the one the request names. */
  async saveAccount(request: AccountRequest): Promise<void> {
    await ReviewsService.SaveAccount(request);
    await this.refreshConfiguration();
    void this.loadEach(this.readableTasks());
  }

  async removeAccount(accountId: string): Promise<void> {
    await ReviewsService.RemoveAccount(accountId);
    await this.refreshConfiguration();
    void this.loadEach(this.readableTasks());
  }

  /** Returns the login of an account, and keeps it. */
  async testAccount(accountId: string): Promise<string> {
    const login = await ReviewsService.TestAccount(accountId);
    this.configuration.update((configuration) => ({
      ...configuration,
      accounts: (configuration.accounts ?? []).map((account) =>
        account.id === accountId ? { ...account, login } : account,
      ),
    }));
    return login;
  }

  /** Returns the login of the first account of a server that works. */
  async testServer(server: GitServer): Promise<string> {
    const accounts = this.accountsOf(server).map((account) => account.id);
    const lent = COMMAND_LINE_ACCOUNTS[server];
    if (lent && this.lendsLogin(server)) {
      accounts.push(lent);
    }
    let failure: unknown = new Error('no account');
    for (const [position, account] of accounts.entries()) {
      try {
        return await this.testAccount(account);
      } catch (error) {
        failure = position === 0 ? error : failure;
      }
    }
    throw failure;
  }

  /** The account of each project whose server has several. */
  async projectAccounts(): Promise<ProjectAccount[]> {
    return inDesktopHost() ? ((await ReviewsService.ProjectAccounts()) ?? []) : [];
  }

  /** Sets who the projects using an account commit as, and the SSH key they push with. */
  async saveAccountIdentity(accountId: string, identity: CommitIdentity): Promise<void> {
    await ReviewsService.SaveAccountIdentity(accountId, identity);
    await this.refreshConfiguration();
  }

  /** The name and email the server gives for an account. */
  suggestIdentity(accountId: string): Promise<CommitIdentity> {
    return ReviewsService.SuggestIdentity(accountId);
  }

  /** The git settings of a project that choosing an account would replace. */
  async identityChanges(projectId: string, accountId: string): Promise<GitSettingChange[]> {
    return inDesktopHost()
      ? ((await ReviewsService.IdentityChanges(projectId, accountId)) ?? [])
      : [];
  }

  /** Chooses the account of a project; empty goes back to the one found. */
  async setProjectAccount(projectId: string, accountId: string): Promise<void> {
    await ReviewsService.SetProjectAccount(projectId, accountId);
    void this.loadEach(this.readableTasks().filter((task) => task.projectId === projectId));
  }

  /** Returns the account the connection of Jenkins or Sonar uses. */
  testConnection(service: ReviewService): Promise<string> {
    return ReviewsService.TestConnection(service);
  }

  async setJenkinsJob(projectId: string, job: string): Promise<void> {
    await ReviewsService.SetJenkinsJob(projectId, job);
    await this.refreshConfiguration();
    void this.loadEach(this.readableTasks());
  }

  async setJenkinsEnabled(projectId: string, enabled: boolean): Promise<void> {
    await ReviewsService.SetJenkinsEnabled(projectId, enabled);
    await this.refreshConfiguration();
    void this.loadEach(this.readableTasks());
  }

  /** Sets the Sonar project of a project; empty goes back to the detected one. */
  async setSonarProject(projectId: string, projectKey: string): Promise<void> {
    await ReviewsService.SetSonarProject(projectId, projectKey);
    await this.refreshConfiguration();
    void this.loadEach(this.readableTasks());
  }

  /** Connects the Jenkins server named by the environment. */
  async useDetectedJenkins(): Promise<void> {
    await ReviewsService.UseDetectedJenkins();
    await this.refreshConfiguration();
    void this.loadEach(this.readableTasks());
  }

  /** The job found on the Jenkins server for each project without a chosen one. */
  async detectJenkinsJobs(): Promise<Record<string, string>> {
    if (!inDesktopHost()) {
      return {};
    }
    const detected = (await ReviewsService.DetectJenkinsJobs()) ?? {};
    return Object.fromEntries(
      Object.entries(detected).filter((entry): entry is [string, string] => !!entry[1]),
    );
  }

  /** Reads where the branch of a task stands. */
  async load(task: Task): Promise<void> {
    if (!inDesktopHost() || task.branch === '' || this.loading().has(task.id)) {
      return;
    }
    this.loading.update((loading) => new Set(loading).add(task.id));
    try {
      const review = await ReviewsService.Review({
        taskId: task.id,
        projectId: task.projectId,
        worktreePath: task.worktreePath,
        branch: task.branch,
      });
      this.readBranches.set(task.id, task.branch);
      this.reviews.update((reviews) => ({ ...reviews, [task.id]: review }));
    } catch {
      // Without a remote or a readable worktree there is nothing to show.
    } finally {
      this.loading.update((loading) => {
        const next = new Set(loading);
        next.delete(task.id);
        return next;
      });
    }
  }

  /** Opens the pull request of a task, then reads its branch again. */
  async openPullRequest(task: Task, request: PullRequestRequest): Promise<PullRequest> {
    const pullRequest = await ReviewsService.OpenPullRequest(request);
    // Shown at once, even when a reading already under way misses it.
    this.reviews.update((reviews) => {
      const review = reviews[task.id];
      return review ? { ...reviews, [task.id]: { ...review, pullRequest } } : reviews;
    });
    void this.load(task);
    return pullRequest;
  }

  /**
   * Starts the Jenkins job of a task's project for its branch: the job of its
   * open pull request when it has one, which Jenkins builds instead.
   */
  async startBuild(task: Task): Promise<void> {
    const pullRequest = this.reviewOf(task.id)?.pullRequest;
    const open = pullRequest?.state === 'open' || pullRequest?.state === 'draft';
    await ReviewsService.StartBuild({
      projectId: task.projectId,
      branch: task.branch,
      pullRequestNumber: open ? pullRequest.number : 0,
    });
    await this.load(task);
  }

  /** Tells that a build of a task ended, with a link to it. */
  private announceBuild(event: BuildFinishedEvent): void {
    const task = this.tasks.tasks().find((candidate) => candidate.id === event.taskId);
    const message =
      event.provider === 'sonar'
        ? (GATE_RESULT_MESSAGES[event.status] ?? 'Quality gate of {task} changed')
        : (BUILD_RESULT_MESSAGES[event.status] ?? 'Build of {task} finished');
    const action = event.url
      ? { label: 'Open', run: () => void Browser.OpenURL(event.url) }
      : undefined;
    this.toasts.show(
      this.i18n.t(message, { task: task?.title ?? event.branch }),
      event.status === 'passing' ? 'success' : 'error',
      action,
    );
  }

  /** Reads the branches of tasks, a few at a time. */
  private async loadEach(tasks: Task[]): Promise<void> {
    const queue = [...tasks];
    const worker = async () => {
      for (let task = queue.shift(); task; task = queue.shift()) {
        await this.load(task);
      }
    };
    await Promise.all(Array.from({ length: PARALLEL_READINGS }, worker));
  }
}

/** Tells two lists of tasks apart by their branches, not by their statuses. */
function keyOf(tasks: Task[]): string {
  return tasks.map((task) => `${task.id}:${task.branch}`).join('\n');
}

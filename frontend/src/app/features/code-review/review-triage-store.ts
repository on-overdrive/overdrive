import { Injectable, computed, effect, inject, signal } from '@angular/core';
import { Service as CodeReviewService, type Triage } from '@backend/features/codereview';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { AgentsStore } from '@core/workspace/agents-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { changedSince, fingerprintFiles, keepRecent, type RememberedTriage } from './triage-memory';

const TRIAGES_STORAGE_KEY = 'overdrive.review.triages';

/** Where the triage of a task stands. */
interface TriageState {
  /** The last analysis that ended, with what it read and when. */
  remembered?: RememberedTriage;
  pending: boolean;
  error: string;
}

const IDLE: TriageState = { pending: false, error: '' };

/**
 * Asks an agent, on demand, which changes of the task deserve attention. The
 * last analysis of each task is kept between launches, with when it ran and
 * what it read, so the findings of the files changed since show as stale.
 */
@Injectable({ providedIn: 'root' })
export class ReviewTriageStore {
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  private readonly changes = inject(WorktreeChangesStore);
  private readonly agents = inject(AgentsStore);
  private readonly i18n = inject(I18nStore);

  private readonly states = signal<Record<string, TriageState>>(readRemembered());
  private readonly requests = new Map<string, ReturnType<typeof CodeReviewService.Triage>>();

  private readonly taskId = computed(() => this.tasks.selectedTask()?.id ?? '');
  private readonly state = computed(() => this.states()[this.taskId()] ?? IDLE);
  readonly triage = computed(() => this.state().remembered?.triage);
  readonly analysedAt = computed(() => this.state().remembered?.analysedAt ?? 0);
  readonly pending = computed(() => this.state().pending);
  readonly error = computed(() => this.state().error);
  /** The files changed since the analysis read them. */
  readonly changedPaths = computed(() => {
    const remembered = this.state().remembered;
    return remembered
      ? changedSince(remembered.files, this.changes.againstBase())
      : new Set<string>();
  });
  /** The changes moved since the triage read them. */
  readonly stale = computed(() => this.changedPaths().size > 0);

  constructor() {
    effect(() => {
      const remembered: Record<string, RememberedTriage> = {};
      for (const [taskId, state] of Object.entries(this.states())) {
        if (state.remembered) {
          remembered[taskId] = state.remembered;
        }
      }
      try {
        localStorage.setItem(TRIAGES_STORAGE_KEY, JSON.stringify(keepRecent(remembered)));
      } catch {
        // The analyses last until the window closes.
      }
    });
  }

  /** Whether the file of a finding changed since the analysis. */
  isStale(path: string): boolean {
    return this.changedPaths().has(path);
  }
  readonly agentName = computed(() => this.agents.displayName(this.agents.defaultProvider()));

  findingsOf(path: string) {
    return (this.triage()?.findings ?? []).filter((finding) => finding.path === path);
  }

  async run(): Promise<void> {
    const task = this.tasks.selectedTask();
    const project = task ? this.projects.find(task.projectId) : undefined;
    if (!inDesktopHost() || !task?.worktreePath || !project || this.pending()) {
      return;
    }
    const taskId = task.id;
    const files = fingerprintFiles(this.changes.againstBase());
    this.set(taskId, { ...(this.states()[taskId] ?? IDLE), pending: true, error: '' });
    const request = CodeReviewService.Triage({
      worktreePath: task.worktreePath,
      baseRevision: this.changes.baseBranch(),
      providerIdentifier: this.agents.defaultProvider(),
      language: this.i18n.language(),
    });
    this.requests.set(taskId, request);
    try {
      const triage = await request;
      this.set(taskId, {
        remembered: { triage, files, analysedAt: Date.now() },
        pending: false,
        error: '',
      });
    } catch (error) {
      if (this.requests.get(taskId) === request) {
        this.set(taskId, {
          ...this.states()[taskId],
          pending: false,
          error: readFailure(error).message,
        });
      }
    } finally {
      if (this.requests.get(taskId) === request) {
        this.requests.delete(taskId);
      }
    }
  }

  cancel(): void {
    const taskId = this.taskId();
    const request = this.requests.get(taskId);
    this.requests.delete(taskId);
    this.set(taskId, { ...this.state(), pending: false });
    void request?.cancel();
  }

  private set(taskId: string, state: TriageState): void {
    this.states.update((states) => ({ ...states, [taskId]: state }));
  }
}

function readRemembered(): Record<string, TriageState> {
  try {
    const stored = JSON.parse(localStorage.getItem(TRIAGES_STORAGE_KEY) ?? '{}') as Record<
      string,
      RememberedTriage
    >;
    return Object.fromEntries(
      Object.entries(stored)
        .filter(([, remembered]) => remembered?.triage && typeof remembered.analysedAt === 'number')
        .map(([taskId, remembered]) => [taskId, { remembered, pending: false, error: '' }]),
    );
  } catch {
    return {};
  }
}

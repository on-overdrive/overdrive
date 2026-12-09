import { Injectable, computed, inject, signal } from '@angular/core';
import { Service as CodeReviewService, type Triage } from '@backend/features/codereview';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { AgentsStore } from '@core/workspace/agents-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { changesFingerprint } from './review-order';

/** Where the triage of a task stands. */
interface TriageState {
  triage?: Triage;
  /** The changes the triage read, to tell when they moved since. */
  fingerprint: string;
  pending: boolean;
  error: string;
}

const IDLE: TriageState = { fingerprint: '', pending: false, error: '' };

/**
 * Asks an agent, on demand, which changes of the task deserve attention. One
 * triage is kept for each task while the application runs.
 */
@Injectable({ providedIn: 'root' })
export class ReviewTriageStore {
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  private readonly changes = inject(WorktreeChangesStore);
  private readonly agents = inject(AgentsStore);
  private readonly i18n = inject(I18nStore);

  private readonly states = signal<Record<string, TriageState>>({});
  private readonly requests = new Map<string, ReturnType<typeof CodeReviewService.Triage>>();

  private readonly taskId = computed(() => this.tasks.selectedTask()?.id ?? '');
  private readonly state = computed(() => this.states()[this.taskId()] ?? IDLE);
  readonly triage = computed(() => this.state().triage);
  readonly pending = computed(() => this.state().pending);
  readonly error = computed(() => this.state().error);
  /** The changes moved since the triage read them. */
  readonly stale = computed(
    () =>
      this.triage() !== undefined &&
      this.state().fingerprint !== changesFingerprint(this.changes.againstBase()),
  );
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
    const fingerprint = changesFingerprint(this.changes.againstBase());
    this.set(taskId, { ...(this.states()[taskId] ?? IDLE), pending: true, error: '' });
    const request = CodeReviewService.Triage({
      worktreePath: task.worktreePath,
      baseRevision: project.baseBranch,
      providerIdentifier: this.agents.defaultProvider(),
      language: this.i18n.language(),
    });
    this.requests.set(taskId, request);
    try {
      const triage = await request;
      this.set(taskId, { triage, fingerprint, pending: false, error: '' });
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

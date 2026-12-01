import { computed, inject, Injectable, signal } from '@angular/core';
import {
  TaskKind,
  type TaskStatus,
  type Task,
  type TaskRemovedEvent,
  type TaskStatusChangedEvent,
  type WorktreeCreationProgressEvent,
} from '@backend/domain';
import {
  Service as TasksService,
  type CreateRequest,
  type DeleteRequest,
  type RemovalRisks,
} from '@backend/features/tasks';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { forgetChanged, tasksNeedingAttention, type SeenStatuses } from './attention';
import { SelectionStore } from './selection-store';

/**
 * Every task, kept in sync with the backend events, and the actions on them.
 */
@Injectable({ providedIn: 'root' })
export class TasksStore {
  private readonly selection = inject(SelectionStore);

  readonly tasks = signal<Task[]>([]);
  /** The latest preparation step of tasks being created. */
  readonly progress = signal<Record<string, WorktreeCreationProgressEvent>>({});

  readonly selectedTask = computed(() =>
    this.tasks().find((task) => task.id === this.selection.taskId()),
  );
  private readonly seen = signal<SeenStatuses>({});
  readonly needingAttention = computed(() => tasksNeedingAttention(this.tasks(), this.seen()));

  constructor() {
    void this.refresh();
    onRuntimeEvent<Task>('task:changed', (task) => this.upsert(task));
    onRuntimeEvent<TaskStatusChangedEvent>('task:status-changed', (event) => {
      this.seen.update((seen) => forgetChanged(seen, event.taskId, event.status));
      this.tasks.update((tasks) =>
        tasks.map((task) => (task.id === event.taskId ? { ...task, status: event.status } : task)),
      );
    });
    onRuntimeEvent<TaskRemovedEvent>('task:removed', (event) => this.forget(event.taskId));
    onRuntimeEvent<WorktreeCreationProgressEvent>('worktree:creation-progress', (event) =>
      this.progress.update((progress) => ({ ...progress, [event.taskId]: event })),
    );
  }

  async refresh(): Promise<void> {
    if (inDesktopHost()) {
      this.tasks.set((await TasksService.List()) ?? []);
    }
  }

  forProject(projectId: string): Task[] {
    return this.tasks().filter((task) => task.projectId === projectId);
  }

  async create(request: CreateRequest): Promise<Task> {
    const task = await TasksService.Create(request);
    this.upsert(task);
    this.selection.select(task.id);
    return task;
  }

  start(taskId: string): Promise<void> {
    return TasksService.Start(taskId);
  }

  /** Runs an agent in a terminal of a workspace, new or resumed. */
  startAgent(
    taskId: string,
    terminalId: string,
    providerIdentifier: string,
    resume: boolean,
    sessionId = '',
  ): Promise<void> {
    return TasksService.StartAgent({ taskId, terminalId, providerIdentifier, resume, sessionId });
  }

  /** The workspace of the project folder itself. */
  mainOf(projectId: string): Task | undefined {
    return this.tasks().find(
      (task) => task.projectId === projectId && task.kind === TaskKind.TaskKindMain,
    );
  }

  resume(taskId: string): Promise<void> {
    return TasksService.Resume(taskId);
  }

  stop(taskId: string): Promise<void> {
    return TasksService.Stop(taskId);
  }

  async rename(taskId: string, title: string): Promise<void> {
    this.upsert(await TasksService.Rename(taskId, title));
  }

  async remove(request: DeleteRequest): Promise<void> {
    await TasksService.Delete(request);
    this.forget(request.taskId);
  }

  /** What deleting a task would lose, read before asking for confirmation. */
  deletionRisks(taskId: string): Promise<RemovalRisks> {
    return TasksService.DeletionRisks(taskId);
  }

  /** Whether the worktree of a task lost its checkout, as when another tool removed it. */
  async worktreeMissing(taskId: string): Promise<boolean> {
    return inDesktopHost() ? TasksService.WorktreeMissing(taskId) : false;
  }

  restoreWorktree(taskId: string): Promise<void> {
    return TasksService.RestoreWorktree(taskId);
  }

  /** The user looks at a task: it stops asking for them until it changes. */
  acknowledge(taskId: string, status: TaskStatus): void {
    this.seen.update((seen) => ({ ...seen, [taskId]: status }));
  }

  markSeen(taskId: string): void {
    void TasksService.MarkSeen(taskId);
  }

  /** Selects the next or previous task of the list, for keyboard navigation. */
  selectSibling(offset: number): void {
    const tasks = this.tasks();
    if (tasks.length === 0) {
      return;
    }
    const index = tasks.findIndex((task) => task.id === this.selection.taskId());
    const next = tasks[(index + offset + tasks.length) % tasks.length];
    this.selection.select(next.id);
  }

  private upsert(task: Task): void {
    this.tasks.update((tasks) =>
      tasks.some((existing) => existing.id === task.id)
        ? tasks.map((existing) => (existing.id === task.id ? task : existing))
        : [task, ...tasks],
    );
  }

  private forget(taskId: string): void {
    this.tasks.update((tasks) => tasks.filter((task) => task.id !== taskId));
    if (this.selection.taskId() === taskId) {
      this.selection.select('');
    }
  }
}

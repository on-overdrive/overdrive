import { computed, inject, Injectable, signal } from '@angular/core';
import {
  TaskKind,
  type Task,
  type WorkflowChecksChangedEvent,
  type WorkflowHoldChangedEvent,
  type WorkflowTaskMovedEvent,
} from '@backend/domain';
import {
  Owner,
  Service as WorkflowsService,
  type Hold,
  type Link,
  type Placement,
  type Stage,
  type Workflow,
} from '@backend/features/workflows';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { BotsStore } from '@core/workspace/bots-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { entryStage, factoryTask, withTests, type FactoryTask } from './factory-task';
import { placesOf, stageBox, type Point } from './graph-geometry';
import { InstructionsStore } from './instructions-store';
import { QuestionsStore } from './questions-store';
import { testBadge } from './test-badge';
import { TestListsStore } from './test-lists-store';
import { withEntryStage, withStage, withStageOnLink } from './workflow-edits';
import { arranged, withPlacesOf } from './workflow-layout';
import { workflowFrom, type WorkflowTemplate } from './workflow-templates';

const WORKFLOW_STORAGE_KEY = 'overdrive.factory-workflow';

/** The workflows of the factory, the tasks in their stages, and what is on screen. */
@Injectable({ providedIn: 'root' })
export class FactoryStore {
  private readonly tasksStore = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  private readonly panels = inject(PanelsStore);
  private readonly bots = inject(BotsStore);
  private readonly reviews = inject(ReviewsStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  private readonly instructions = inject(InstructionsStore);
  private readonly questions = inject(QuestionsStore);
  private readonly testLists = inject(TestListsStore);

  readonly loaded = signal(false);
  readonly workflows = signal<Workflow[]>([]);
  /** The last save, for the next one to wait: they reach the backend in order. */
  private saving: Promise<unknown> = Promise.resolve();
  private readonly placements = signal<Placement[]>([]);
  /** The tasks that wait for the checks of their project. */
  private readonly checkingTaskIds = signal<ReadonlySet<string>>(new Set());
  /** The tasks whose agent should have moved them on. */
  private readonly holds = signal<ReadonlyMap<string, Hold>>(new Map());
  /** Whether the templates show, to add a workflow to those that exist. */
  readonly choosing = signal(false);
  /** The workflow being edited as it was before, to come back to it. */
  private readonly original = signal<Workflow | undefined>(undefined);
  /** Whether the workflow on screen is being edited. */
  readonly editing = computed(() => {
    const original = this.original();
    return original !== undefined && original.id === this.workflow()?.id;
  });

  private readonly chosenWorkflowId = signal(readChosenWorkflow());
  readonly workflow = computed<Workflow | undefined>(
    () =>
      this.workflows().find((workflow) => workflow.id === this.chosenWorkflowId()) ??
      this.workflows()[0],
  );
  private readonly chosenStageId = signal('');
  readonly stage = computed<Stage | undefined>(() => {
    const workflow = this.workflow();
    return (
      workflow?.stages?.find((stage) => stage.id === this.chosenStageId()) ??
      (workflow && entryStage(workflow))
    );
  });
  private readonly chosenTaskId = signal('');
  readonly selected = computed(() =>
    this.inWorkflow().find((entry) => entry.task.id === this.chosenTaskId()),
  );

  /** Whether the choice of another workflow or a task is open, which Escape closes first. */
  readonly covered = computed(
    () => (this.choosing() && this.workflows().length > 0) || this.selected() !== undefined,
  );

  /**
   * The tasks of every workflow: those created from the factory or added to it,
   * in the projects of the sidebar. None while the factory is off: a review then goes
   * through no stage.
   */
  readonly tasks = computed<FactoryTask[]>(() => {
    if (!this.panels.factoryEnabled()) {
      return [];
    }
    const visible = new Set(this.projects.visible().map((project) => project.id));
    const placements = new Map(this.placements().map((place) => [place.taskId, place]));
    return this.tasksStore
      .tasks()
      .filter(
        (task) =>
          task.kind === TaskKind.TaskKindWorktree &&
          visible.has(task.projectId) &&
          !this.bots.botOfTask(task.id),
      )
      .map((task) =>
        factoryTask(
          task,
          this.workflows(),
          placements.get(task.id),
          this.reviews.reviewOf(task.id)?.pullRequest?.state,
          this.questions.askingTaskIds().has(task.id),
          this.checkingTaskIds().has(task.id),
          this.holds().get(task.id),
        ),
      )
      .filter((entry) => entry !== undefined)
      .map((entry) => withTests(entry, testBadge(this.testLists.progress().get(entry.task.id))));
  });
  /** Every task of the factory, in the same order whatever changes in them. */
  readonly everyTaskId = computed(() =>
    this.tasks()
      .map((entry) => entry.task.id)
      .sort(),
  );
  /** Where a task is. */
  entryOf(taskId: string): FactoryTask | undefined {
    return this.tasks().find((entry) => entry.task.id === taskId);
  }

  /** The tasks of the workflow on screen. */
  readonly inWorkflow = computed(() =>
    this.tasks().filter((entry) => entry.workflowId === this.workflow()?.id),
  );
  /** The tasks waiting for the user, in every workflow. */
  readonly waiting = computed(() => this.tasks().filter((entry) => entry.needsUser));

  constructor() {
    void this.refresh();
    // The agents move their tasks, and the pull requests too.
    onRuntimeEvent<WorkflowTaskMovedEvent>('workflows:task-moved', (event) => this.follow(event));
    onRuntimeEvent<WorkflowChecksChangedEvent>('workflows:checks-changed', (event) =>
      this.followChecks(event),
    );
    onRuntimeEvent<WorkflowHoldChangedEvent>('workflows:hold-changed', () => void this.readHolds());
  }

  private followChecks({ taskId, running }: WorkflowChecksChangedEvent): void {
    this.checkingTaskIds.update((checking) => {
      const others = [...checking].filter((id) => id !== taskId);
      return new Set(running ? [...others, taskId] : others);
    });
  }

  /** Stops the checks of a task, which stays in its stage. */
  async cancelChecks({ task }: FactoryTask): Promise<void> {
    try {
      await WorkflowsService.CancelChecks(task.id);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  private async readHolds(): Promise<void> {
    try {
      this.keepHolds(await WorkflowsService.Holds());
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  private keepHolds(holds: Hold[] | null): void {
    this.holds.set(new Map((holds ?? []).map((hold) => [hold.taskId, hold])));
  }

  /** Has the agent of a stalled task go on. */
  async resume({ task }: FactoryTask): Promise<void> {
    try {
      await WorkflowsService.Resume(task.id);
    } catch (error) {
      this.toasts.showFailure(error);
    }
    await this.readHolds();
  }

  private follow(event: WorkflowTaskMovedEvent): void {
    void this.refresh();
    const title = this.tasksStore.tasks().find((task) => task.id === event.taskId)?.title ?? '';
    if (event.stopped) {
      this.toasts.show(
        this.i18n.t('{task} came back to {stage} too often: it is your turn', {
          task: title,
          stage: event.stage,
        }),
        'warning',
      );
    } else if (event.problem) {
      this.toasts.show(
        this.i18n.t('{task} is now in {stage}, but its agent was not told: {problem}', {
          task: title,
          stage: event.stage,
          problem: event.problem,
        }),
        'warning',
      );
    }
  }

  async refresh(): Promise<void> {
    if (!inDesktopHost()) {
      this.loaded.set(true);
      return;
    }
    try {
      const [workflows, placements, checking, holds] = await Promise.all([
        WorkflowsService.List(),
        WorkflowsService.Placements(),
        WorkflowsService.Checking(),
        WorkflowsService.Holds(),
      ]);
      this.keepHolds(holds);
      this.workflows.set(workflows ?? []);
      this.placements.set(placements ?? []);
      this.checkingTaskIds.set(new Set(checking ?? []));
      this.loaded.set(true);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  showWorkflow(workflowId: string): void {
    this.choosing.set(false);
    this.chosenWorkflowId.set(workflowId);
    this.chosenStageId.set('');
    this.chosenTaskId.set('');
    storeChosenWorkflow(workflowId);
  }

  showStage(stageId: string): void {
    this.chosenStageId.set(stageId);
    this.chosenTaskId.set('');
  }

  /** Shows the settings of a stage, to change them. */
  editStage(stageId: string): void {
    this.showStage(stageId);
    this.startEditing();
  }

  /** Edits the workflow on screen: each change is saved at once, until cancelled. */
  startEditing(): void {
    if (!this.editing()) {
      this.original.set(this.workflow());
    }
  }

  finishEditing(): void {
    this.original.set(undefined);
  }

  /** Puts the workflow back as it was before it was edited; the changes can be had again. */
  async cancelEditing(): Promise<void> {
    const original = this.original();
    const edited = this.workflow();
    if (!this.editing() || !original || !edited) {
      return;
    }
    this.finishEditing();
    // The same workflow read again is another object.
    if (JSON.stringify(edited) !== JSON.stringify(original)) {
      this.toasts.show(this.i18n.t('The changes are discarded'), 'information', {
        label: 'Undo',
        run: () => void this.save(edited),
      });
      await this.save(original);
    }
  }

  showTask(entry: FactoryTask): void {
    if (entry.workflowId !== this.workflow()?.id) {
      this.showWorkflow(entry.workflowId);
    }
    this.chosenStageId.set(entry.stage.id);
    this.chosenTaskId.set(entry.task.id);
  }

  /** Shows the next task waiting for the user, around the list. */
  showNextWaiting(): void {
    const waiting = this.waiting();
    const position = waiting.findIndex((entry) => entry.task.id === this.chosenTaskId());
    const next = waiting[(position + 1) % waiting.length];
    if (next) {
      this.showTask(next);
    }
  }

  create(template: WorkflowTemplate): Promise<void> {
    return this.add(
      workflowFrom(template, (text) => this.i18n.t(text)),
      template.custom ?? false,
    );
  }

  /** Adds a workflow that is not saved yet and shows it, to edit at once or not. */
  async add(added: Workflow, editing: boolean): Promise<void> {
    try {
      const workflow = await WorkflowsService.Save(added);
      this.workflows.update((workflows) => [...workflows, workflow]);
      this.showWorkflow(workflow.id);
      this.finishEditing();
      if (editing) {
        this.startEditing();
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Resolves once the changes made so far reached the backend. */
  async whenSaved(): Promise<void> {
    await this.saving;
  }

  /** Changes the workflow on screen, and saves it. */
  async edit(change: (workflow: Workflow) => Workflow): Promise<void> {
    const workflow = this.workflow();
    if (workflow) {
      await this.save(change(workflow));
    }
  }

  /** Adds a stage after the chosen one, and chooses it. */
  addStage(): Promise<void> {
    const added = { id: crypto.randomUUID(), name: this.i18n.t('New stage') };
    const after = this.stage();
    const saved = this.edit((workflow) => withStage(workflow, added, after));
    this.showStage(added.id);
    return saved;
  }

  /** Adds a stage in the middle of a link, that of the input without one, and shows its settings. */
  insertStage(link?: Link): Promise<void> {
    const added = { id: crypto.randomUUID(), name: this.i18n.t('New stage') };
    this.startEditing();
    const saved = this.edit((workflow) =>
      link ? withStageOnLink(workflow, added, link) : withEntryStage(workflow, added),
    );
    this.showStage(added.id);
    return saved;
  }

  /** Arranges the stages of the workflow on screen by themselves; their places can be had again. */
  async arrange(heightOf: (stage: Stage) => number): Promise<void> {
    const before = this.workflow();
    if (!before) {
      return;
    }
    this.toasts.show(this.i18n.t('The stages are arranged'), 'information', {
      label: 'Undo',
      run: () => {
        const current = this.workflows().find((workflow) => workflow.id === before.id);
        if (current) {
          void this.save(withPlacesOf(current, before));
        }
      },
    });
    await this.save(arranged(before, heightOf));
  }

  /** Puts a workflow back as it was, places included. */
  restore(workflow: Workflow): Promise<void> {
    return this.save(workflow);
  }

  /** Replaces a workflow by a changed version, arranged again when its graph is another. */
  async replace(changed: Workflow): Promise<void> {
    const before = this.workflows().find((workflow) => workflow.id === changed.id);
    if (!before) {
      return;
    }
    const heightOf = (stage: Stage) => {
      const placed = this.tasks().filter(
        (entry) => entry.workflowId === changed.id && entry.stage.id === stage.id,
      );
      return stageBox(stage, placesOf(placed)).height;
    };
    await this.save(graphOf(before) === graphOf(changed) ? changed : arranged(changed, heightOf));
  }

  rename(workflow: Workflow, name: string): Promise<void> {
    return this.save({ ...workflow, name });
  }

  async moveStage(workflow: Workflow, stageId: string, position: Point): Promise<void> {
    await this.save({
      ...workflow,
      stages: (workflow.stages ?? []).map((stage) =>
        stage.id === stageId ? { ...stage, ...position } : stage,
      ),
    });
  }

  /** Puts a closed workflow back, after the others, and shows it. */
  async reopen(workflowId: string): Promise<void> {
    try {
      const workflow = await WorkflowsService.Reopen(workflowId);
      this.workflows.update((workflows) => [...workflows, workflow]);
      this.showWorkflow(workflow.id);
      // Its tasks come back with it.
      await this.refresh();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Takes a workflow out of the factory, once its last changes are saved. */
  async close(workflowId: string): Promise<void> {
    try {
      await this.whenSaved();
      await WorkflowsService.Close(workflowId);
      this.workflows.update((workflows) =>
        workflows.filter((workflow) => workflow.id !== workflowId),
      );
      this.placements.update((placements) =>
        placements.filter((placement) => placement.workflowId !== workflowId),
      );
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Puts a task in a stage, whose owner takes it, and offers to tell its agent. */
  async moveTask(entry: FactoryTask, stageId: string): Promise<void> {
    const workflow = this.workflows().find((candidate) => candidate.id === entry.workflowId);
    const stage = workflow?.stages?.find((candidate) => candidate.id === stageId);
    if (
      (await this.place(entry.task.id, entry.workflowId, stageId, Owner.$zero)) &&
      workflow &&
      stage
    ) {
      await this.instructions.offer(entry.task, stage, workflow);
    }
  }

  /** Puts a task in another workflow, where its pull request leads. */
  async changeWorkflow(entry: FactoryTask, workflow: Workflow): Promise<void> {
    const state = this.reviews.reviewOf(entry.task.id)?.pullRequest?.state;
    const stage = entryStage(workflow, state);
    if (stage && (await this.place(entry.task.id, workflow.id, stage.id, Owner.$zero))) {
      await this.instructions.offer(entry.task, stage, workflow);
    }
  }

  /** Puts a task made elsewhere in a workflow, where its pull request leads. */
  async addTask(task: Task, workflow: Workflow): Promise<void> {
    const stage = entryStage(workflow, this.reviews.reviewOf(task.id)?.pullRequest?.state);
    if (stage && (await this.place(task.id, workflow.id, stage.id, Owner.$zero))) {
      this.toasts.show(this.i18n.t('{task} is in the factory', { task: task.title }), 'success');
      await this.instructions.offer(task, stage, workflow);
    }
  }

  /** Takes a task out of the factory; its worktree stays. */
  async removeTask({ task }: FactoryTask): Promise<void> {
    try {
      await WorkflowsService.TakeOut(task.id);
      this.toasts.show(this.i18n.t('{task} left the factory', { task: task.title }), 'success');
    } catch (error) {
      this.toasts.showFailure(error);
    }
    await this.refresh();
  }

  /** Puts a task in a stage its agent learns of another way: nothing is offered to it. */
  async putIn(entry: FactoryTask, workflowId: string, stageId: string): Promise<void> {
    await this.place(entry.task.id, workflowId, stageId, Owner.$zero);
  }

  async assign(entry: FactoryTask, owner: Owner): Promise<void> {
    await this.place(entry.task.id, entry.workflowId, entry.stage.id, owner);
  }

  /** Reports whether the place is saved. */
  private async place(
    taskId: string,
    workflowId: string,
    stageId: string,
    owner: Owner,
  ): Promise<boolean> {
    const placement: Placement = { taskId, workflowId, stageId, owner };
    const previous = this.placements();
    this.placements.set([
      ...previous.filter((candidate) => candidate.taskId !== taskId),
      placement,
    ]);
    if (workflowId !== this.workflow()?.id) {
      this.showWorkflow(workflowId);
    }
    this.chosenStageId.set(stageId);
    this.chosenTaskId.set(taskId);
    try {
      await WorkflowsService.Place(placement);
      return true;
    } catch (error) {
      this.toasts.showFailure(error);
      await this.refresh();
      return false;
    }
  }

  /** Shows the change at once, and what is saved again when saving fails. */
  private async save(workflow: Workflow): Promise<void> {
    this.workflows.update((workflows) =>
      workflows.map((existing) => (existing.id === workflow.id ? workflow : existing)),
    );
    const saved = this.saving.then(() => WorkflowsService.Save(workflow));
    this.saving = saved.catch(() => undefined);
    try {
      await saved;
    } catch (error) {
      this.toasts.showFailure(error);
      await this.refresh();
    }
  }
}

/** The stages of a workflow and what links them, whatever they hold. */
function graphOf(workflow: Workflow): string {
  const stages = (workflow.stages ?? []).map((stage) => stage.id);
  const links = (workflow.links ?? []).map((link) => `${link.fromStageId} ${link.toStageId}`);
  return JSON.stringify([stages.sort(), links.sort()]);
}

function readChosenWorkflow(): string {
  try {
    return localStorage.getItem(WORKFLOW_STORAGE_KEY) ?? '';
  } catch {
    return '';
  }
}

function storeChosenWorkflow(workflowId: string): void {
  try {
    localStorage.setItem(WORKFLOW_STORAGE_KEY, workflowId);
  } catch {
    // The choice applies to this session only.
  }
}

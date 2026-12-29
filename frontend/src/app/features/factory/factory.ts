import {
  Component,
  computed,
  contentChild,
  DestroyRef,
  effect,
  inject,
  output,
  TemplateRef,
  untracked,
} from '@angular/core';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { EmptyState } from '@shared/empty-state/empty-state';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { Icon } from '@shared/icon/icon';
import { LoadingIndicator } from '@shared/loading-indicator/loading-indicator';
import { ResizeHandle } from '@shared/resize-handle/resize-handle';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';
import { BlueprintsStore } from './blueprints-store';
import { ALL_PROJECTS, FactoryStore } from './factory-store';
import { NewTaskButton } from './new-task-button/new-task-button';
import { NewTasks } from './new-tasks';
import { QuestionsStore } from './questions-store';
import { SideWidthStore } from './side-width-store';
import { StageEditor } from './stage-editor/stage-editor';
import { StageTasks } from './stage-tasks/stage-tasks';
import { TaskDetails } from './task-details/task-details';
import { TaskQuestions, type RequestContext } from './task-questions/task-questions';
import { WorkflowChooser } from './workflow-chooser/workflow-chooser';
import { WorkflowGraph } from './workflow-graph/workflow-graph';
import { WorkflowTabs } from './workflow-tabs/workflow-tabs';

/** How often the questions of the agents are looked for: no event tells those of a terminal. */
const QUESTION_CHECK_INTERVAL_MILLISECONDS = 2000;
/** Leaves a chat the time to show before the factory hands the questions back. */
const UNWATCH_DELAY_MILLISECONDS = 1000;

/** The tasks of every project in the stages of a workflow, over the whole window. */
@Component({
  selector: 'app-factory',
  imports: [
    EmptyState,
    NewTaskButton,
    TranslatePipe,
    Icon,
    IconButton,
    LoadingIndicator,
    ResizeHandle,
    SelectMenu,
    StageEditor,
    StageTasks,
    TaskDetails,
    TaskQuestions,
    WorkflowChooser,
    WorkflowGraph,
    WorkflowTabs,
  ],
  templateUrl: './factory.html',
  styleUrl: './factory.css',
})
export class Factory {
  protected readonly store = inject(FactoryStore);
  protected readonly blueprints = inject(BlueprintsStore);
  protected readonly side = inject(SideWidthStore);
  protected readonly panels = inject(PanelsStore);
  private readonly selection = inject(SelectionStore);
  private readonly projects = inject(ProjectsStore);
  private readonly i18n = inject(I18nStore);

  private readonly newTasks = inject(NewTasks);
  private readonly questions = inject(QuestionsStore);
  /** What draws the request of an agent. */
  protected readonly requestTemplate = contentChild<TemplateRef<RequestContext>>(TemplateRef);
  /** Asks for the ways to add a project. */
  readonly projectWanted = output<MouseEvent>();

  protected readonly choosing = computed(
    () => this.store.choosing() || this.store.workflows().length === 0,
  );
  protected readonly projectChoices = computed<SelectMenuOption<string>[]>(() => [
    { value: ALL_PROJECTS, label: this.i18n.t('Every project') },
    ...this.projects.visible().map((project) => ({ value: project.id, label: project.name })),
  ]);

  constructor() {
    this.followQuestions();
    // A task created from here shows its details, ready for a message.
    const before = this.selection.taskId();
    effect(() => {
      const taskId = this.selection.taskId();
      const created = untracked(() => this.store.tasks()).find((entry) => entry.task.id === taskId);
      if (created && taskId !== before) {
        untracked(() => this.newTasks.created(created));
      }
    });
    // After the effect above, which places the task the dialog created.
    effect(() => {
      if (!this.selection.projectIdForNewTask()) {
        this.newTasks.forget();
      }
    });
  }

  /** Has the agents ask here while the factory shows, and in their chat or terminal after. */
  private followQuestions(): void {
    const taskIds = computed(() => this.store.everyTaskId().join(' '));
    effect(() => {
      const watched = taskIds().split(' ').filter(Boolean);
      untracked(() => void this.questions.watch(watched));
    });
    void this.questions.check();
    const timer = setInterval(
      () => void this.questions.check(),
      QUESTION_CHECK_INTERVAL_MILLISECONDS,
    );
    const stopListening = onRuntimeEvent(
      'conversation:requests-changed',
      () => void this.questions.check(),
    );
    inject(DestroyRef).onDestroy(() => {
      clearInterval(timer);
      stopListening();
      setTimeout(() => {
        if (!this.panels.factoryOpen()) {
          void this.questions.watch([]);
        }
      }, UNWATCH_DELAY_MILLISECONDS);
    });
  }
}

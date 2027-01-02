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
import { SelectionStore } from '@core/workspace/selection-store';
import { EmptyState } from '@shared/empty-state/empty-state';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { LoadingIndicator } from '@shared/loading-indicator/loading-indicator';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { SplitHandle } from '@shared/split-handle/split-handle';
import { FactoryEscape } from './factory-escape';
import { FactoryHistory } from './factory-history/factory-history';
import { FactoryStore } from './factory-store';
import { FactoryViewStore, type FactoryView } from './factory-view-store';
import { Island } from './island/island';
import { IslandsStore } from './islands-store';
import { QuestionsStore } from './questions-store';
import { ReadyIssues } from './ready-issues/ready-issues';
import { ReadyIssuesStore } from './ready-issues-store';
import { StageEditor } from './stage-editor/stage-editor';
import { StageTasks } from './stage-tasks/stage-tasks';
import { TaskDetails } from './task-details/task-details';
import type { RequestContext } from './task-questions/task-questions';
import { WorkflowChooser } from './workflow-chooser/workflow-chooser';
import { WorkflowFigures } from './workflow-figures/workflow-figures';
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
    FactoryHistory,
    TranslatePipe,
    Icon,
    Island,
    LoadingIndicator,
    ReadyIssues,
    SegmentedControl,
    SplitHandle,
    StageEditor,
    StageTasks,
    TaskDetails,
    WorkflowChooser,
    WorkflowFigures,
    WorkflowGraph,
    WorkflowTabs,
  ],
  templateUrl: './factory.html',
  styleUrl: './factory.css',
  hostDirectives: [FactoryEscape],
})
export class Factory {
  protected readonly store = inject(FactoryStore);
  protected readonly views = inject(FactoryViewStore);
  protected readonly viewOptions: SegmentOption<FactoryView>[] = [
    { value: 'graph', label: 'Graph', icon: 'factory' },
    { value: 'chat', label: 'Chat', icon: 'comment' },
    { value: 'figures', label: 'Stats', icon: 'gauge' },
    { value: 'history', label: 'History', icon: 'history' },
  ];
  protected readonly readyIssues = inject(ReadyIssuesStore);
  protected readonly islands = inject(IslandsStore);
  private readonly panels = inject(PanelsStore);
  private readonly selection = inject(SelectionStore);

  private readonly questions = inject(QuestionsStore);
  /** What draws the request of an agent. */
  protected readonly requestTemplate = contentChild<TemplateRef<RequestContext>>('agentRequest');
  /** What draws the text of an agent. */
  protected readonly textTemplate = contentChild<TemplateRef<{ $implicit: string }>>('agentText');
  /** Asks for the ways to add a project. */
  readonly projectWanted = output<MouseEvent>();

  protected readonly choosing = computed(
    () => this.store.choosing() || this.store.workflows().length === 0,
  );

  constructor() {
    this.followQuestions();
    // A task created from here shows its details, ready for a message, once its
    // place is known too.
    let shown = this.selection.taskId();
    effect(() => {
      const created = this.store.entryOf(this.selection.taskId());
      if (created && created.task.id !== shown) {
        shown = created.task.id;
        untracked(() => this.store.showTask(created));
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
      this.readyIssues.offered.set(false);
      stopListening();
      setTimeout(() => {
        if (!this.panels.factoryOpen()) {
          void this.questions.watch([]);
        }
      }, UNWATCH_DELAY_MILLISECONDS);
    });
  }
}

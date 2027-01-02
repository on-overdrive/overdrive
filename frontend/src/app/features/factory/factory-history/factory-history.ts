import {
  Component,
  computed,
  DestroyRef,
  effect,
  ElementRef,
  inject,
  input,
  type TemplateRef,
  untracked,
  viewChild,
} from '@angular/core';
import { MoveResult } from '@backend/features/workflows';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { AgentsStore } from '@core/workspace/agents-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { EmptyState } from '@shared/empty-state/empty-state';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { LoadingIndicator } from '@shared/loading-indicator/loading-indicator';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';
import { FactoryHistoryLineRow } from '../factory-history-line/factory-history-line';
import { FactoryHistoryPager } from '../factory-history-pager/factory-history-pager';
import { FactoryHistorySearch } from '../factory-history-search/factory-history-search';
import { FactoryHistoryStore, UNKNOWN_AGENT } from '../factory-history-store';
import { FactoryStore } from '../factory-store';

/** What tells that something happened to a task. */
const EVENTS = [
  'workflows:task-moved',
  'workflows:checks-changed',
  'workflows:hold-changed',
  'task:removed',
];
const RESULTS: [MoveResult, string][] = [
  [MoveResult.$zero, 'All results'],
  [MoveResult.MovePassed, 'Checks passed'],
  [MoveResult.MoveFailed, 'Failures'],
  [MoveResult.MoveCut, 'Checks cut short'],
];

/** What happened to the tasks of every workflow, the last things first. */
@Component({
  selector: 'app-factory-history',
  imports: [
    EmptyState,
    FactoryHistoryLineRow,
    FactoryHistoryPager,
    FactoryHistorySearch,
    LoadingIndicator,
    SelectMenu,
    TranslatePipe,
  ],
  templateUrl: './factory-history.html',
  styleUrl: './factory-history.css',
})
export class FactoryHistory {
  protected readonly store = inject(FactoryHistoryStore);
  private readonly agents = inject(AgentsStore);
  private readonly factory = inject(FactoryStore);
  private readonly tasks = inject(TasksStore);
  private readonly i18n = inject(I18nStore);

  /** What draws the text of an agent. */
  readonly textTemplate = input<TemplateRef<{ $implicit: string }>>();

  private readonly scroller = viewChild<ElementRef<HTMLElement>>('scroller');

  protected readonly taskOptions = computed(() => {
    const known = new Set([...(this.store.choices()?.taskIds ?? []), this.store.taskId()]);
    const tasks = this.tasks.tasks().filter(({ id }) => known.has(id));
    const options = tasks.map(({ id, title }) => ({ value: id, label: title }));
    const chosen = this.store.taskId();
    if (chosen && !options.some(({ value }) => value === chosen)) {
      options.push({ value: chosen, label: this.i18n.t('Deleted task') });
    }
    return this.withAll('All tasks', options);
  });
  protected readonly agentOptions = computed(() => {
    const agents = this.store.choices()?.agents ?? [];
    const options = agents
      .filter(Boolean)
      .map((agent) => ({ value: agent, label: this.agents.displayName(agent) }));
    const unknown = { value: UNKNOWN_AGENT, label: this.i18n.t('Not known') };
    return [
      ...this.withAll('All agents', options),
      ...(agents.includes('') || this.store.agent() === UNKNOWN_AGENT ? [unknown] : []),
    ];
  });
  protected readonly resultOptions = computed(() =>
    RESULTS.map(([value, label]) => ({ value, label: this.i18n.t(label) })),
  );

  constructor() {
    /** Changes each time the user does something with a task, which no event tells. */
    const places = computed(() =>
      this.factory
        .tasks()
        .map(({ task, workflowId, stage, owner, hold }) =>
          [task.id, workflowId, stage.id, owner, hold?.since].join(' '),
        )
        .join(),
    );
    effect(() => {
      this.store.taskId();
      this.store.agent();
      this.store.result();
      // A search is for what shows, which another language changes.
      this.i18n.t('Not known');
      untracked(() => void this.store.read());
    });
    let known = places();
    effect(() => {
      if (places() !== known) {
        known = places();
        untracked(() => void this.store.readAgain());
      }
    });
    // Another page starts at its top.
    effect(() => {
      this.store.place();
      this.scroller()?.nativeElement.scrollTo?.({ top: 0 });
    });
    const stops = EVENTS.map((event) => onRuntimeEvent(event, () => void this.store.readAgain()));
    inject(DestroyRef).onDestroy(() => stops.forEach((stop) => stop()));
  }

  private withAll(label: string, options: SelectMenuOption<string>[]): SelectMenuOption<string>[] {
    const sorted = options.sort((one, other) => one.label.localeCompare(other.label));
    return [{ value: '', label: this.i18n.t(label) }, ...sorted];
  }
}

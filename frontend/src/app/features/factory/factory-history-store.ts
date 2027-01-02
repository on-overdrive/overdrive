import { computed, inject, Injectable, signal } from '@angular/core';
import {
  MoveResult,
  Service as WorkflowsService,
  type HistoryChoices,
  type HistoryFilter,
  type HistoryPage,
} from '@backend/features/workflows';
import { ToastStore } from '@core/notifications/toast-store';
import { factoryHistoryLine } from './factory-history-lines';
import { FactoryStore } from './factory-store';
import { FactoryViewStore } from './factory-view-store';
import { HistoryNames } from './history-names';

/** Stands for the events that do not tell their agent: no provider is called so. */
export const UNKNOWN_AGENT = '?';

/** A page to read, of the history as it was when its reading began. */
interface Turn {
  page: number;
  reading: number;
}

/** What happened to the tasks of every workflow, filtered and searched, by page. */
@Injectable({ providedIn: 'root' })
export class FactoryHistoryStore {
  private readonly factory = inject(FactoryStore);
  private readonly names = inject(HistoryNames);
  private readonly toasts = inject(ToastStore);
  private readonly views = inject(FactoryViewStore);

  /** The filters; empty for everything. */
  readonly taskId = signal('');
  readonly agent = signal('');
  readonly result = signal<MoveResult>(MoveResult.$zero);
  /** What is typed in the search, which is read a moment later. */
  readonly typed = signal('');
  private readonly text = computed(() => this.typed().trim());
  readonly filtered = computed(
    () => !!(this.taskId() || this.agent() || this.result() || this.text()),
  );

  /** What the whole history holds, whatever shows; undefined before the first reading. */
  readonly choices = signal<HistoryChoices | undefined>(undefined);
  readonly page = signal<HistoryPage | undefined>(undefined);
  readonly lines = computed(() =>
    (this.page()?.lines ?? []).map((line) => factoryHistoryLine(line, this.factory.workflows())),
  );
  /** Changes with the page on screen, its filters and its search, but not with what happens. */
  readonly place = signal('');
  /** The task whose events show alone; empty while those of several may. */
  readonly shownTaskId = signal('');
  /** Whether the events come from several workflows, to tell which. */
  readonly severalWorkflows = computed(() => (this.choices()?.workflowIds ?? []).length > 1);

  /** What the page on screen was asked with. */
  private filter?: HistoryFilter;
  /** Counts the readings, so a slow one never replaces a newer one. */
  private readings = 0;
  private reading: Promise<void> = Promise.resolve();

  /** Reads the first page of the history as it is now. */
  read(): Promise<void> {
    return this.follow(async (isLatest) => {
      const agent = this.agent();
      const filter = {
        taskId: this.taskId(),
        agent: agent === UNKNOWN_AGENT ? '' : agent,
        agentUnknown: agent === UNKNOWN_AGENT,
        result: this.result(),
      };
      const text = this.text();
      const choices = await WorkflowsService.HistoryChoices();
      if (!isLatest()) {
        return;
      }
      this.choices.set(choices);
      const search = this.names.search(text, choices);
      await this.show({ ...filter, search, page: 1, reading: 0 }, isLatest);
    });
  }

  /** Follows what happens. Past the first page, the lines stay where the user reads them. */
  async readAgain(): Promise<void> {
    const page = this.page();
    await (page && page.page > 1 ? this.turn(page) : this.read());
  }

  async turnTo(number: number): Promise<void> {
    const before = this.place();
    // A reading under way may be that of the same page, with something new.
    await this.reading;
    const page = this.page();
    if (page && this.place() === before) {
      await this.turn({ page: number, reading: page.reading });
    }
  }

  clearFilters(): void {
    this.taskId.set('');
    this.agent.set('');
    this.result.set(MoveResult.$zero);
    this.typed.set('');
  }

  /** Shows the history of one task, in place of the graph. */
  showTask(taskId: string): void {
    this.clearFilters();
    this.taskId.set(taskId);
    this.factory.finishEditing();
    this.views.view.set('history');
  }

  private turn({ page, reading }: Turn): Promise<void> {
    const { filter } = this;
    return this.follow(async (isLatest) => {
      if (filter) {
        await this.show({ ...filter, page, reading }, isLatest);
      }
    });
  }

  private async show(filter: HistoryFilter, isLatest: () => boolean): Promise<void> {
    const page = await WorkflowsService.PastMoves(filter);
    // What was typed since asks for something else, which is read in a moment.
    if (!isLatest() || filter.search.text !== this.text()) {
      return;
    }
    const { taskId, agent, agentUnknown, result, search } = filter;
    this.filter = filter;
    this.page.set(page);
    this.shownTaskId.set(taskId);
    this.place.set(JSON.stringify([taskId, agent, agentUnknown, result, search.text, page.page]));
  }

  private follow(read: (isLatest: () => boolean) => Promise<void>): Promise<void> {
    const number = ++this.readings;
    this.reading = read(() => number === this.readings).catch((error: unknown) =>
      this.toasts.showFailure(error),
    );
    return this.reading;
  }
}

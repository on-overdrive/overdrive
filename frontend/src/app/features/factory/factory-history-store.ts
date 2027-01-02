import { computed, inject, Injectable, signal } from '@angular/core';
import {
  MoveResult,
  Service as WorkflowsService,
  type PastMoves,
} from '@backend/features/workflows';
import { ToastStore } from '@core/notifications/toast-store';
import { factoryHistoryLines } from './factory-history-lines';
import { FactoryStore } from './factory-store';
import { FactoryViewStore } from './factory-view-store';

/** How many events each reading adds. */
const PAGE = 100;
/** Stands for the events that do not tell their agent: no provider is called so. */
export const UNKNOWN_AGENT = '?';

/** What happened to the tasks of every workflow, filtered, as far back as the user went. */
@Injectable({ providedIn: 'root' })
export class FactoryHistoryStore {
  private readonly factory = inject(FactoryStore);
  private readonly toasts = inject(ToastStore);
  private readonly views = inject(FactoryViewStore);

  /** The filters; empty for everything. */
  readonly taskId = signal('');
  readonly agent = signal('');
  readonly result = signal<MoveResult>(MoveResult.$zero);
  readonly filtered = computed(() => !!(this.taskId() || this.agent() || this.result()));

  /** What was read last; undefined before the first reading. */
  readonly past = signal<PastMoves | undefined>(undefined);
  readonly lines = computed(() =>
    factoryHistoryLines(this.past()?.moves ?? [], this.factory.workflows()),
  );
  /** The task whose events show alone; empty while those of several may. */
  readonly shownTaskId = signal('');
  /** Whether the events shown come from several workflows, to tell which. */
  readonly severalWorkflows = computed(
    () => new Set(this.lines().map(({ workflowId }) => workflowId)).size > 1,
  );
  private limit = PAGE;
  /** The filters of the last reading. */
  private filters = '';
  /** Counts the readings, so a slow one never replaces a newer one. */
  private readings = 0;

  /** Reads what shows again, and from the start once a filter changed. */
  async read(): Promise<void> {
    const reading = ++this.readings;
    const agent = this.agent();
    const filter = {
      taskId: this.taskId(),
      agent: agent === UNKNOWN_AGENT ? '' : agent,
      agentUnknown: agent === UNKNOWN_AGENT,
      result: this.result(),
    };
    const filters = JSON.stringify(filter);
    if (filters !== this.filters) {
      this.filters = filters;
      this.limit = PAGE;
    }
    try {
      const past = await WorkflowsService.PastMoves({ ...filter, limit: this.limit });
      if (reading === this.readings) {
        this.past.set(past);
        this.shownTaskId.set(filter.taskId);
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Goes further back. */
  async readOlder(): Promise<void> {
    this.limit += PAGE;
    await this.read();
  }

  clearFilters(): void {
    this.taskId.set('');
    this.agent.set('');
    this.result.set(MoveResult.$zero);
  }

  /** Shows the history of one task, in place of the graph. */
  showTask(taskId: string): void {
    this.clearFilters();
    this.taskId.set(taskId);
    this.factory.finishEditing();
    this.views.view.set('history');
  }
}

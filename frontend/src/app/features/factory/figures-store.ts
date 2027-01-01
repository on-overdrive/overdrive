import { computed, inject, Injectable, signal } from '@angular/core';
import { Service as UsageService, type TokenHistory } from '@backend/features/usage';
import { Service as WorkflowsService, type Figures } from '@backend/features/workflows';
import { ToastStore } from '@core/notifications/toast-store';
import { taskTotalsOf } from '@core/usage/token-tasks';

/** How far back the figures go. */
export type FiguresPeriod = 'week' | 'month' | 'all';

/** Their days, 0 for since the start. */
const DAYS: Record<FiguresPeriod, number> = { week: 7, month: 30, all: 0 };

/** The figures of a workflow over a period, and what its finished tasks cost. */
@Injectable({ providedIn: 'root' })
export class FiguresStore {
  private readonly toasts = inject(ToastStore);

  readonly period = signal<FiguresPeriod>('month');
  readonly figures = signal<Figures | undefined>(undefined);
  private readonly tokens = signal<TokenHistory | undefined>(undefined);
  /** Counts the readings, so a slow one never replaces a newer one. */
  private readings = 0;
  private shownWorkflowId = '';

  /** The average cost of the finished tasks whose cost is known; undefined without any. */
  readonly averageCost = computed(() => {
    const tokens = this.tokens();
    const finished = new Set(this.figures()?.finishedTaskIds ?? []);
    const costs = tokens
      ? taskTotalsOf(tokens, '')
          .filter(({ key, apiCost }) => finished.has(key) && apiCost > 0)
          .map(({ apiCost }) => apiCost)
      : [];
    return costs.length > 0 ? costs.reduce((sum, cost) => sum + cost, 0) / costs.length : undefined;
  });

  async read(workflowId: string): Promise<void> {
    const reading = ++this.readings;
    if (workflowId !== this.shownWorkflowId) {
      this.shownWorkflowId = workflowId;
      this.figures.set(undefined);
    }
    try {
      const figures = await WorkflowsService.Figures(workflowId, DAYS[this.period()]);
      if (reading === this.readings) {
        this.figures.set(figures);
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Reads the costs, which may take a moment: every transcript changed since is read. */
  async readCosts(): Promise<void> {
    try {
      this.tokens.set(await UsageService.TokenHistory());
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

import { Component, computed, effect, inject, untracked } from '@angular/core';
import type { StageFigures } from '@backend/features/workflows';
import { dollars } from '@core/usage/token-format';
import { EmptyState } from '@shared/empty-state/empty-state';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { LoadingIndicator } from '@shared/loading-indicator/loading-indicator';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { timeUntil } from '@shared/time-until';
import { FactoryStore } from '../factory-store';
import { FiguresStore, type FiguresPeriod } from '../figures-store';

/** Under this many tasks, a share would say more than is known. */
const LEAST_FOR_SHARE = 5;
const NOTHING = '–';

/** How the workflow on screen does: how long its stages take, and what comes back. */
@Component({
  selector: 'app-workflow-figures',
  imports: [EmptyState, LoadingIndicator, SegmentedControl, TranslatePipe],
  templateUrl: './workflow-figures.html',
  styleUrl: './workflow-figures.css',
})
export class WorkflowFigures {
  private readonly factory = inject(FactoryStore);
  private readonly i18n = inject(I18nStore);
  protected readonly store = inject(FiguresStore);

  protected readonly periods: SegmentOption<FiguresPeriod>[] = [
    { value: 'week', label: '7 days' },
    { value: 'month', label: '30 days' },
    { value: 'all', label: 'All time' },
  ];

  protected readonly empty = computed(() =>
    (this.store.figures()?.stages ?? []).every((stage) => !stage.arrived && !stage.now),
  );
  protected readonly totals = computed(() => {
    const figures = this.store.figures();
    const finished = figures?.finishedTaskIds?.length ?? 0;
    const cost = this.store.averageCost();
    return [
      { label: 'Finished tasks', value: `${finished}` },
      { label: 'Right the first time', value: this.share(figures?.firstPass ?? 0, finished) },
      {
        label: 'Median time to finish',
        value: finished > 0 ? lasting(figures!.medianSeconds) : NOTHING,
      },
      {
        label: 'Average cost of a finished task',
        value: cost === undefined ? NOTHING : dollars(this.i18n.language(), cost),
      },
    ];
  });
  protected readonly stages = computed(() => {
    const stages = this.store.figures()?.stages ?? [];
    const longest = Math.max(...stages.map((stage) => stage.totalSeconds));
    return stages.map((stage) => ({
      id: stage.stageId,
      name: stage.name,
      longest: longest > 0 && stage.totalSeconds === longest,
      cells: this.cellsOf(stage),
    }));
  });

  constructor() {
    void this.store.readCosts();
    /** Changes each time a task of the workflow moves. */
    const places = computed(() =>
      this.factory
        .inWorkflow()
        .map((entry) => `${entry.task.id}:${entry.stage.id}`)
        .join(' '),
    );
    effect(() => {
      const workflowId = this.factory.workflow()?.id;
      this.store.period();
      places();
      if (workflowId) {
        untracked(() => void this.store.read(workflowId));
      }
    });
  }

  private cellsOf(stage: StageFigures): string[] {
    return [
      `${stage.now}`,
      stage.now > 0 ? lasting(stage.oldestSeconds) : NOTHING,
      `${stage.left}`,
      stage.left > 0 ? lasting(stage.medianSeconds) : NOTHING,
      stage.left > 0 ? lasting(stage.slowSeconds) : NOTHING,
      stage.rounds > 0
        ? new Intl.NumberFormat(this.i18n.language(), { maximumFractionDigits: 1 }).format(
            stage.rounds,
          )
        : NOTHING,
      this.share(stage.passedFirst, stage.checked),
    ];
  }

  private share(part: number, whole: number): string {
    if (whole === 0) {
      return NOTHING;
    }
    return whole < LEAST_FOR_SHARE
      ? this.i18n.t('{part} of {whole}', { part, whole })
      : new Intl.NumberFormat(this.i18n.language(), { style: 'percent' }).format(part / whole);
  }
}

/** A duration, such as "2h 15m". */
function lasting(seconds: number): string {
  return timeUntil(new Date(seconds * 1000), 0);
}

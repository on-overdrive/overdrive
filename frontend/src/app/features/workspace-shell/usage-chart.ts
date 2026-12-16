import { Component, computed, inject, input, signal } from '@angular/core';
import type { Projection, WindowPoint } from '@backend/features/usage';
import { I18nStore } from '@shared/i18n/i18n-store';
import { timeOfDay } from '@shared/time-of-day';
import { axisLabelsOf } from './usage-chart-labels';

const WIDTH = 360;
const HEIGHT = 140;
const PADDING = { top: 10, right: 12, bottom: 22, left: 34 };
const PLOT_WIDTH = WIDTH - PADDING.left - PADDING.right;
const PLOT_HEIGHT = HEIGHT - PADDING.top - PADDING.bottom;
const GRID_PERCENTAGES = [0, 50, 100];

/** A point of the chart in pixels, with what it stands for. */
interface PlottedPoint {
  x: number;
  y: number;
  at: Date;
  percentage: number;
}

/**
 * The share of a plan window used since it started, as one line, extended
 * as a dashed curve to the reset: the recent pace, then the usual pace of
 * each hour of the day. Hovering shows the nearest sample.
 */
@Component({
  selector: 'app-usage-chart',
  templateUrl: './usage-chart.html',
  styleUrl: './usage-chart.css',
})
export class UsageChart {
  readonly points = input.required<WindowPoint[]>();
  readonly projection = input<Projection | null>(null);
  readonly startsAt = input.required<string>();
  readonly resetsAt = input.required<string>();
  readonly usedPercentage = input.required<number>();

  protected readonly width = WIDTH;
  protected readonly height = HEIGHT;
  protected readonly padding = PADDING;
  private readonly i18n = inject(I18nStore);
  protected readonly hovered = signal<PlottedPoint | undefined>(undefined);

  private readonly start = computed(() => new Date(this.startsAt()).getTime());
  private readonly end = computed(() => new Date(this.resetsAt()).getTime());

  protected readonly grid = computed(() =>
    GRID_PERCENTAGES.map((percentage) => ({ percentage, y: this.yOf(percentage) })),
  );

  /** The samples, ending with the share used now. */
  protected readonly plotted = computed<PlottedPoint[]>(() => {
    const now = Date.now();
    const samples = this.points().map((point) => ({
      at: new Date(point.at),
      percentage: point.percentage,
    }));
    samples.push({ at: new Date(now), percentage: this.usedPercentage() });
    return samples.map((sample) => ({
      ...sample,
      x: this.xOf(sample.at.getTime()),
      y: this.yOf(sample.percentage),
    }));
  });

  protected readonly line = computed(() =>
    this.plotted()
      .map((point, index) => `${index === 0 ? 'M' : 'L'}${point.x},${point.y}`)
      .join(' '),
  );

  /** From now to the limit, or to the reset when the limit is not reached. */
  protected readonly projectionLine = computed(() => {
    const projection = this.projection();
    const last = this.plotted().at(-1);
    if (!projection || !last) {
      return '';
    }
    // The expected usage bends with the hours of the day; without it, a line.
    const path = (projection.path ?? []).slice(1);
    if (path.length === 0) {
      const endAt = projection.limitAt ? new Date(projection.limitAt).getTime() : this.end();
      const endPercentage = projection.limitAt ? 100 : projection.percentageAtReset;
      path.push({ at: new Date(endAt).toISOString(), percentage: endPercentage });
    }
    return [
      `M${last.x},${last.y}`,
      ...path.map(
        (point) => `L${this.xOf(new Date(point.at).getTime())},${this.yOf(point.percentage)}`,
      ),
    ].join(' ');
  });

  protected readonly nowX = computed(() => this.xOf(Date.now()));

  protected readonly axisLabels = computed(() =>
    axisLabelsOf(
      { x: PADDING.left, anchor: 'start', text: this.formatTime(this.start()) },
      { x: this.nowX(), anchor: 'middle', text: this.i18n.t('now') },
      { x: WIDTH - PADDING.right, anchor: 'end', text: this.formatTime(this.end()) },
    ),
  );

  protected readonly summary = computed(() => {
    const projection = this.projection();
    const used = Math.round(this.usedPercentage());
    if (!projection) {
      return this.i18n.t('{used}% of the limit used.', { used });
    }
    return projection.limitAt
      ? this.i18n.t('{used}% of the limit used, on pace to reach it at {time}.', {
          used,
          time: this.formatTime(projection.limitAt),
        })
      : this.i18n.t('{used}% of the limit used, on pace for {percentage}% at the reset.', {
          used,
          percentage: Math.round(projection.percentageAtReset),
        });
  });

  /** Snaps the crosshair to the sample nearest the pointer. */
  protected hover(event: PointerEvent, svg: Element): void {
    const box = svg.getBoundingClientRect();
    const x = ((event.clientX - box.left) / box.width) * WIDTH;
    const nearest = this.plotted().reduce<PlottedPoint | undefined>(
      (closest, point) =>
        !closest || Math.abs(point.x - x) < Math.abs(closest.x - x) ? point : closest,
      undefined,
    );
    this.hovered.set(nearest);
  }

  protected tooltipOf(point: PlottedPoint): string {
    return `${this.formatTime(point.at)} · ${Math.round(point.percentage)}%`;
  }

  private formatTime(time: string | number | Date): string {
    return timeOfDay(time, this.i18n.language());
  }

  private xOf(time: number): number {
    const span = Math.max(1, this.end() - this.start());
    const ratio = Math.min(1, Math.max(0, (time - this.start()) / span));
    return PADDING.left + ratio * PLOT_WIDTH;
  }

  private yOf(percentage: number): number {
    const ratio = Math.min(100, Math.max(0, percentage)) / 100;
    return PADDING.top + (1 - ratio) * PLOT_HEIGHT;
  }
}

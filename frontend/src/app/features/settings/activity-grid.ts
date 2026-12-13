import { Component, computed, inject, input, output } from '@angular/core';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import {
  ACTIVITY_LEVELS,
  levelOf,
  levelThresholds,
  measured,
  monthMarks,
  type ActivityCell,
  type ActivityMeasure,
} from './activity-days';

/** The rows named on the side, from zero for Monday; the others go without saying. */
const NAMED_ROWS = [0, 2, 4];

/** A year of days, a column for each week: the busier the day, the stronger its shade. */
@Component({
  selector: 'app-activity-grid',
  imports: [TranslatePipe],
  template: `
    <div class="grid" role="group" [attr.aria-label]="'Activity' | t">
      @for (month of months(); track month.week) {
        <span class="month" aria-hidden="true" [style.grid-column]="month.week + 2">{{
          month.name
        }}</span>
      }
      @for (weekday of weekdays(); track weekday.row) {
        <span class="weekday" aria-hidden="true" [style.grid-row]="weekday.row + 2">{{
          weekday.name
        }}</span>
      }
      @for (square of squares(); track square.cell.day.day) {
        <span
          class="cell"
          role="img"
          [attr.data-level]="square.level"
          [class.outside]="square.cell.day.day < since()"
          [attr.aria-label]="describe()(square.cell)"
          [style.grid-column]="square.column"
          [style.grid-row]="square.row"
          (mouseenter)="hovered.emit(square.cell)"
        ></span>
      }
    </div>
    <div class="legend" aria-hidden="true">
      {{ 'Less' | t }}
      @for (level of legend; track level) {
        <span class="swatch" [attr.data-level]="level"></span>
      }
      {{ 'More' | t }}
    </div>
  `,
  styleUrl: './activity-grid.css',
  host: { '(mouseleave)': 'hovered.emit(undefined)' },
})
export class ActivityGrid {
  readonly cells = input.required<ActivityCell[]>();
  readonly measure = input.required<ActivityMeasure>();
  /** The first day of the range, as 2006-01-02: the days before it fade. */
  readonly since = input.required<string>();
  /** What a day reads out, for those who cannot see its shade. */
  readonly describe = input.required<(cell: ActivityCell) => string>();
  /** The day under the pointer. */
  readonly hovered = output<ActivityCell | undefined>();
  private readonly i18n = inject(I18nStore);
  protected readonly legend = [0, ...ACTIVITY_LEVELS];

  protected readonly squares = computed(() => {
    const measure = this.measure();
    const thresholds = levelThresholds(this.cells(), measure);
    // The first column and the first row hold the names.
    return this.cells().map((cell, index) => ({
      cell,
      level: levelOf(measured(cell.day, measure), thresholds),
      column: Math.floor(index / 7) + 2,
      row: (index % 7) + 2,
    }));
  });

  protected readonly months = computed(() => {
    const format = new Intl.DateTimeFormat(this.i18n.language(), { month: 'short' });
    return monthMarks(this.cells()).map(({ week, start }) => ({
      week,
      name: format.format(start),
    }));
  });

  protected readonly weekdays = computed(() => {
    const format = new Intl.DateTimeFormat(this.i18n.language(), { weekday: 'short' });
    return NAMED_ROWS.map((row) => ({ row, name: format.format(this.cells()[row].date) }));
  });
}

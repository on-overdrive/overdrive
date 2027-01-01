import { Component, computed, inject, input, signal } from '@angular/core';
import { Service as ActivityService, type Day, type History } from '@backend/features/activity';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import {
  cellsOf,
  daysFrom,
  isActive,
  streaksOf,
  totalOf,
  type ActivityCell,
  type ActivityMeasure,
} from '../activity-days';
import { ActivityGrid } from '../activity-grid/activity-grid';
import { dateOfDay, dayKey } from '@core/usage/time-range';
import { firstDayOf } from '@core/usage/token-history';

/**
 * What the user did each day of the last year: the sessions of the agents,
 * the commits and their lines, and the pull requests. The totals follow the
 * range of the page, and picking one changes what the grid shows.
 */
@Component({
  selector: 'app-activity-year',
  imports: [TranslatePipe, ActivityGrid],
  templateUrl: './activity-year.html',
  styleUrls: ['../settings-card.css', './activity-year.css'],
})
export class ActivityYear {
  /** The first day counted, as 2006-01-02; every day when empty. */
  readonly since = input.required<string>();
  private readonly i18n = inject(I18nStore);
  protected readonly days = signal<Day[]>([]);
  protected readonly problems = signal<string[]>([]);
  protected readonly reading = signal(true);
  protected readonly measure = signal<ActivityMeasure>('commits');
  protected readonly hovered = signal<ActivityCell | undefined>(undefined);
  private readonly today = new Date();

  protected readonly cells = computed(() => cellsOf(this.days(), this.today));
  private readonly cellsInRange = computed(() => {
    const first = this.since() || firstDayOf(this.days()) || dayKey(this.today);
    return daysFrom(this.days(), dateOfDay(first), this.today);
  });
  protected readonly streaks = computed(() => streaksOf(this.cellsInRange()));
  protected readonly activeDays = computed(
    () => this.cellsInRange().filter((cell) => isActive(cell.day)).length,
  );

  protected readonly totals = computed(() => {
    const total = totalOf(this.cellsInRange());
    return [
      { measure: 'commits', label: 'Commits', value: this.count(total.commits) },
      { measure: 'lines', label: 'Lines of code', value: this.lines(total) },
      {
        measure: 'pullRequests',
        label: 'Pull requests opened',
        value: this.count(total.pullRequestsOpened),
      },
      { measure: 'sessions', label: 'Agent sessions', value: this.count(total.sessions) },
    ] satisfies { measure: ActivityMeasure; label: string; value: string }[];
  });

  /** The day under the pointer, or else how regular the range was. */
  protected readonly readout = computed(() => {
    const cell = this.hovered();
    return cell
      ? this.describe(cell)
      : [
          this.named('Active days', this.activeDays()),
          this.named('Current streak', this.streaks().current),
          this.named('Longest streak', this.streaks().longest),
        ].join(' · ');
  });

  protected readonly describe = (cell: ActivityCell): string => {
    const { day } = cell;
    const date = new Intl.DateTimeFormat(this.i18n.language(), { dateStyle: 'medium' }).format(
      cell.date,
    );
    if (!isActive(day)) {
      return `${date} · ${this.i18n.t('No activity')}`;
    }
    const parts = [date];
    const add = (label: string, count: number) => {
      if (count > 0) {
        parts.push(this.named(label, count));
      }
    };
    add('Commits', day.commits);
    if (day.linesAdded + day.linesRemoved > 0) {
      parts.push(`${this.i18n.t('Lines')}: ${this.lines(day)}`);
    }
    add('PRs opened', day.pullRequestsOpened);
    add('PRs merged', day.pullRequestsMerged);
    add('Sessions', day.sessions);
    return parts.join(' · ');
  };

  constructor() {
    void this.load();
  }

  private named(label: string, count: number): string {
    return `${this.i18n.t(label)}: ${this.count(count)}`;
  }

  private lines(day: Day): string {
    return `+${this.count(day.linesAdded)} −${this.count(day.linesRemoved)}`;
  }

  private count(value: number): string {
    return new Intl.NumberFormat(this.i18n.language(), {
      notation: value < 10_000 ? 'standard' : 'compact',
      maximumFractionDigits: 1,
    }).format(value);
  }

  /** Shows the days kept so far, then those read again. */
  private async load(): Promise<void> {
    try {
      if (inDesktopHost()) {
        this.show(await ActivityService.History());
        this.show(await ActivityService.Refresh());
      }
    } catch (error) {
      this.problems.set([readFailure(error).message]);
    } finally {
      this.reading.set(false);
    }
  }

  private show(history: History): void {
    this.days.set(history.days ?? []);
    this.problems.set(history.problems ?? []);
  }
}

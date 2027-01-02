import { NgTemplateOutlet } from '@angular/common';
import {
  Component,
  computed,
  effect,
  inject,
  input,
  type TemplateRef,
  untracked,
} from '@angular/core';
import { exactTime } from '@shared/exact-time';
import { Excerpt } from '@shared/excerpt/excerpt';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { LoadingIndicator } from '@shared/loading-indicator/loading-indicator';
import type { FactoryHistoryLine } from '../factory-history-lines';
import { TaskMoves } from '../task-moves';

const REPORT_LINES = 12;

/** What a line of the history has to tell: its times, the reports and what the checks printed. */
@Component({
  selector: 'app-factory-history-details',
  imports: [Excerpt, LoadingIndicator, NgTemplateOutlet, TranslatePipe],
  providers: [TaskMoves],
  templateUrl: './factory-history-details.html',
  styleUrl: './factory-history-details.css',
})
export class FactoryHistoryDetails {
  protected readonly history = inject(TaskMoves);
  private readonly i18n = inject(I18nStore);

  readonly line = input.required<FactoryHistoryLine>();
  /** What draws the text of an agent, which the chat knows. */
  readonly textTemplate = input<TemplateRef<{ $implicit: string }>>();
  protected readonly reportLines = REPORT_LINES;

  protected readonly events = computed(() => {
    const whole = new Map(this.history.moves().map((move) => [move.id, move]));
    return this.line().moves.map((move) => ({
      id: move.id,
      when: exactTime(move.movedAt, this.i18n.language()),
      at: move.movedAt,
      report: whole.get(move.id)?.report ?? '',
      output: whole.get(move.id)?.output ?? '',
      files: move.base?.files ?? [],
    }));
  });

  constructor() {
    /** Changes when the line tells something new. */
    const told = computed(() =>
      this.line()
        .moves.map(({ id, movedAt, checks }) => `${id} ${movedAt} ${checks}`)
        .join(),
    );
    effect(() => {
      told();
      untracked(() => void this.history.read(this.line().taskId));
    });
  }
}

import { Component, computed, inject, input } from '@angular/core';
import type { TaskMove, Workflow } from '@backend/features/workflows';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { timeSince } from '@shared/time-since';
import { historyLines } from '../history-lines';

/** How a task came where it is, folded until the user wants it. */
@Component({
  selector: 'app-task-history',
  imports: [TranslatePipe],
  templateUrl: './task-history.html',
  styleUrl: './task-history.css',
})
export class TaskHistory {
  private readonly i18n = inject(I18nStore);

  /** What happened to the task, oldest first. */
  readonly moves = input.required<readonly TaskMove[]>();
  /** Its workflow, whose links tell the moves that send it back. */
  readonly workflow = input<Workflow>();
  /** The move whose report shows elsewhere. */
  readonly reported = input<TaskMove>();

  /** The last things first. */
  protected readonly lines = computed(() =>
    historyLines(this.moves(), this.workflow()).map((line) => ({
      ...line,
      since: this.since(line.moves[0]),
      texts: line.moves.flatMap((move) => this.textsOf(move)),
    })),
  );

  /** What an agent told, and what checks printed. */
  private textsOf(move: TaskMove) {
    const report = move.id === this.reported()?.id ? '' : move.report;
    const since = this.since(move);
    return [
      { title: 'Report', content: report, printed: false, since },
      { title: 'Output of the checks', content: move.output, printed: true, since },
    ].filter(({ content }) => content);
  }

  private since(move: TaskMove): string {
    return timeSince(move.movedAt, this.i18n.language());
  }
}

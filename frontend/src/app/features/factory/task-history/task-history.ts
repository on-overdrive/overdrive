import { Component, computed, effect, inject, input, signal, untracked } from '@angular/core';
import {
  BaseResult,
  CheckResult,
  Mover,
  Owner,
  Service as WorkflowsService,
  type TaskMove,
} from '@backend/features/workflows';
import { ToastStore } from '@core/notifications/toast-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { timeSince } from '@shared/time-since';
import type { FactoryTask } from '../factory-task';

/** How many of the last moves show at first. */
const SHOWN_AT_FIRST = 5;

const MOVERS: Record<string, string> = {
  [Mover.MoverAgent]: 'Agent',
  [Mover.MoverUser]: 'You',
  [Mover.MoverPullRequest]: 'Pull request',
  [Mover.MoverChecks]: 'Checks',
};

const CHECKS: Record<string, string> = {
  [CheckResult.CheckRunning]: 'Checks running',
  [CheckResult.CheckPassed]: 'Checks passed',
  [CheckResult.CheckFailed]: 'Checks failed',
  [CheckResult.CheckChanged]: 'Files changed during the checks',
  [CheckResult.CheckMissing]: 'Not checked',
  [CheckResult.CheckCancelled]: 'Checks cancelled',
  [CheckResult.CheckInterrupted]: 'Checks interrupted',
};

/** What bringing in the base gave; one already up to date goes without saying. */
const BASES: Record<string, string> = {
  [BaseResult.BaseMerged]: 'Merged the latest {branch}',
  [BaseResult.BaseConflicts]: 'Conflicts with {branch}',
  [BaseResult.BaseBlocked]: 'Uncommitted work kept the latest base out',
  [BaseResult.BaseUnknown]: 'The target of the pull request could not be read',
};

/** Whether an agent was done in its stage, and left the user its pull request to merge. */
function waitsForMerge(move: TaskMove | undefined): boolean {
  return move?.movedBy === Mover.MoverAgent && move.fromStageId === move.toStageId;
}

/** What the agent of the stage before reported, and how the task came where it is. */
@Component({
  selector: 'app-task-history',
  imports: [TranslatePipe],
  templateUrl: './task-history.html',
  styleUrl: './task-history.css',
})
export class TaskHistory {
  private readonly i18n = inject(I18nStore);
  private readonly toasts = inject(ToastStore);
  readonly entry = input.required<FactoryTask>();

  private readonly moves = signal<TaskMove[]>([]);
  private readonly everyMove = signal(false);
  /** Counts the readings, so a slow one never replaces a newer one. */
  private readings = 0;

  protected readonly more = computed(
    () => !this.everyMove() && this.moves().length > SHOWN_AT_FIRST,
  );
  /** The last moves first. */
  protected readonly lines = computed(() => {
    const latest = [...this.moves()].reverse();
    return (this.everyMove() ? latest : latest.slice(0, SHOWN_AT_FIRST)).map((move) => ({
      move,
      moved: move.fromStage !== '' && move.fromStage !== move.toStage,
      by: MOVERS[move.movedBy] ?? '',
      checks: CHECKS[move.checks] ?? '',
      base: BASES[move.base?.result ?? ''] ?? '',
      branch: move.base?.branch ?? '',
      stale: !!move.base?.stale,
      failed: move.checks === CheckResult.CheckFailed || move.checks === CheckResult.CheckChanged,
      since: timeSince(move.movedAt, this.i18n.language()),
    }));
  });
  /** What the agent told of its work, for a user who takes over. */
  protected readonly report = computed(() => {
    const arrival = this.moves()
      .filter((move) => move.fromStageId !== move.toStageId || waitsForMerge(move))
      .at(-1);
    const forUser = this.entry().owner === Owner.OwnerHuman || this.entry().stage.final;
    return forUser && arrival?.toStageId === this.entry().stage.id ? arrival : undefined;
  });
  protected readonly stopped = computed(
    () => this.entry().owner === Owner.OwnerHuman && this.moves().at(-1)?.stopped === true,
  );

  protected readonly toMerge = computed(
    () => this.entry().owner === Owner.OwnerHuman && waitsForMerge(this.moves().at(-1)),
  );

  constructor() {
    // The entry is another object each time something happens to the task.
    effect(() => {
      const { id } = this.entry().task;
      untracked(() => void this.read(id));
    });
  }

  protected showEveryMove(): void {
    this.everyMove.set(true);
  }

  private async read(taskId: string): Promise<void> {
    const reading = ++this.readings;
    try {
      const moves = await WorkflowsService.Moves(taskId);
      if (reading === this.readings) {
        this.moves.set(moves ?? []);
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

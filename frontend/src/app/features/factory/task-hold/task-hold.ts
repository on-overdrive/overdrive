import { Component, computed, input, output } from '@angular/core';
import { HoldReason, type Hold } from '@backend/features/workflows';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';

const REASONS: Record<string, string> = {
  [HoldReason.HoldPaused]:
    'Automatic work is paused for now: the task goes on by itself once usage drops, if its agent still runs',
  [HoldReason.HoldNotTold]: 'Its agent did not get the instruction of this stage',
  [HoldReason.HoldStopped]: 'Its agent stopped before finishing this stage',
  [HoldReason.HoldTurnEnded]:
    'Its agent ended its turn without finishing this stage: it may wait for your answer',
  [HoldReason.HoldInterrupted]: 'Overdrive closed while the checks of the project ran',
};

/** Why a task does not move on, and the button that has its agent go on. */
@Component({
  selector: 'app-task-hold',
  imports: [Icon, TranslatePipe],
  templateUrl: './task-hold.html',
  styleUrl: './task-hold.css',
})
export class TaskHold {
  readonly hold = input.required<Hold>();
  readonly resumed = output<void>();
  protected readonly reason = computed(() => REASONS[this.hold().reason] ?? '');
}

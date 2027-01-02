import { Component, computed, inject, input } from '@angular/core';
import type { PullRequest } from '@backend/features/reviews';
import { HoldReason, Owner } from '@backend/features/workflows';
import { openExternalUrl } from '@core/runtime/external-link';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { FactoryStore } from '../factory-store';
import type { FactoryTask } from '../factory-task';
import type { MainAction, Situation } from '../task-situation';

const HOLDS: Record<string, string> = {
  [HoldReason.HoldPaused]:
    'Automatic work is paused for now: the task goes on by itself once usage drops, if its agent still runs',
  [HoldReason.HoldNotTold]: 'Its agent did not get the instruction of this stage',
  [HoldReason.HoldStopped]: 'Its agent stopped before finishing this stage',
  [HoldReason.HoldTurnEnded]:
    'Its agent ended its turn without finishing this stage: it may wait for your answer',
  [HoldReason.HoldInterrupted]: 'Overdrive closed while the checks of the project ran',
};

const REASONS: Partial<Record<Situation, string>> = {
  checking: 'The checks of its project run: the task moves on once they pass',
  stopped:
    'It came back to this stage too often, so it is your turn: see what blocks it, then move it or give it back to its agent',
  toMerge: 'Its agent is done: merge its pull request to end the task, or ask for changes',
  taken: 'You took this task over from its agent',
};

const ACTIONS: Record<Situation, 'cancel' | 'resume' | 'merge' | 'giveBack'> = {
  checking: 'cancel',
  paused: 'resume',
  stalled: 'resume',
  stopped: 'giveBack',
  toMerge: 'merge',
  taken: 'giveBack',
};

/** Why a task is where it is, and what makes it go on. */
@Component({
  selector: 'app-task-state',
  imports: [Icon, TranslatePipe],
  templateUrl: './task-state.html',
  styleUrl: './task-state.css',
})
export class TaskState {
  protected readonly store = inject(FactoryStore);

  readonly entry = input.required<FactoryTask>();
  readonly situation = input.required<Situation>();
  readonly main = input<MainAction>();
  readonly pullRequest = input<PullRequest>();

  protected readonly action = computed(() => ACTIONS[this.situation()]);
  protected readonly reason = computed(
    () => REASONS[this.situation()] ?? HOLDS[this.entry().hold?.reason ?? ''] ?? '',
  );

  protected giveBack(): void {
    void this.store.assign(this.entry(), Owner.OwnerAgent);
  }

  protected open(url: string): void {
    void openExternalUrl(url);
  }
}

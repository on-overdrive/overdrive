import { Component, computed, inject, input, output } from '@angular/core';
import type { Options } from '@backend/features/stayawake';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { sleepCountdown } from '../sleep-countdown';
import { StayAwakeStore } from '../stay-awake-store';

/** The options of staying awake, above the status bar. */
@Component({
  selector: 'app-stay-awake-panel',
  imports: [Icon, TranslatePipe],
  host: { '(document:keydown.escape)': '$event.preventDefault(); closed.emit()' },
  templateUrl: './stay-awake-panel.html',
  styleUrls: ['../../workspace-shell/attention-panel.css', './stay-awake-panel.css'],
})
export class StayAwakePanel {
  readonly closed = output<void>();
  /** The time now, ticking while the computer counts down to sleep. */
  readonly now = input(0);
  protected readonly store = inject(StayAwakeStore);
  protected readonly state = this.store.state;

  protected readonly countdown = computed(() => sleepCountdown(this.state().sleepsAt, this.now()));

  protected readonly summary = computed(() => {
    const state = this.state();
    if (!state.active) {
      return 'The computer sleeps as usual';
    }
    if (state.sleepsAt > 0) {
      return 'Every agent is done: the computer sleeps in {time}';
    }
    if (state.workingAgents === 0) {
      return 'Awake, no agent at work';
    }
    return state.workingAgents === 1 ? 'Awake, 1 agent at work' : 'Awake, {count} agents at work';
  });

  protected change(change: Partial<Options>): void {
    void this.store.setOptions({ ...this.state().options, ...change });
  }

  protected rest(): void {
    this.closed.emit();
    void this.store.restScreen();
  }
}

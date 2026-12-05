import { Injectable, computed, effect, inject, signal } from '@angular/core';
import { Service as StayAwakeService, type Options, type State } from '@backend/features/stayawake';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/** The class of the document while low power calms the interface. */
const LOW_POWER_CLASS = 'low-power';

const INITIAL_STATE: State = {
  active: false,
  supported: false,
  options: { sleepWhenDone: true, lowPower: false },
  workingAgents: 0,
  sleepsAt: 0,
};

/**
 * Keeps the computer awake while agents work: the screen may turn off and
 * the session lock, and the computer sleeps once every agent is done.
 */
@Injectable({ providedIn: 'root' })
export class StayAwakeStore {
  private readonly toasts = inject(ToastStore);

  readonly state = signal<State>(INITIAL_STATE);
  readonly active = computed(() => this.state().active);
  readonly lowPower = computed(() => this.state().active && this.state().options.lowPower);
  /** Whether the computer is about to sleep, every agent being done. */
  readonly countingDown = computed(() => this.state().sleepsAt > 0);

  constructor() {
    effect(() => document.documentElement.classList.toggle(LOW_POWER_CLASS, this.lowPower()));
    if (!inDesktopHost()) {
      return;
    }
    void this.refresh();
    onRuntimeEvent('stayawake:changed', () => void this.refresh());
  }

  async refresh(): Promise<void> {
    this.state.set(await StayAwakeService.State());
  }

  /** Keeps the computer awake with the options chosen last. */
  start(options: Options = this.state().options): Promise<void> {
    return this.apply(() => StayAwakeService.Start(options));
  }

  stop(): Promise<void> {
    return this.apply(() => StayAwakeService.Stop());
  }

  toggle(): Promise<void> {
    return this.active() ? this.stop() : this.start();
  }

  setOptions(options: Options): Promise<void> {
    return this.apply(() => StayAwakeService.SetOptions(options));
  }

  /** Locks the session and turns the screen off now. */
  async restScreen(): Promise<void> {
    try {
      await StayAwakeService.RestScreen();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  private async apply(change: () => Promise<State>): Promise<void> {
    try {
      this.state.set(await change());
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

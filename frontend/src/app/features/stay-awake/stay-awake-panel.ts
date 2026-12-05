import { Component, computed, inject, input, output } from '@angular/core';
import type { Options } from '@backend/features/stayawake';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { sleepCountdown } from './sleep-countdown';
import { StayAwakeStore } from './stay-awake-store';

/** The options of staying awake, above the status bar. */
@Component({
  selector: 'app-stay-awake-panel',
  imports: [Icon, TranslatePipe],
  host: { '(document:keydown.escape)': 'closed.emit()' },
  template: `
    <div class="backdrop" (click)="closed.emit()"></div>
    <section class="panel" role="dialog" [attr.aria-label]="'Stay awake' | t">
      <header>{{ 'Stay awake' | t }}</header>
      @if (!state().supported) {
        <p class="summary">{{ 'This system cannot keep the computer awake.' | t }}</p>
      } @else {
        <p class="summary" [class.countdown]="state().sleepsAt > 0">
          {{ summary() | t: { count: state().workingAgents, time: countdown() } }}
        </p>
        <label class="row">
          <span class="text">
            <span class="title">{{ 'Keep the computer awake' | t }}</span>
            <span class="details">{{
              'The screen can turn off and lock; closing the lid of a laptop still puts it to sleep.'
                | t
            }}</span>
          </span>
          <input
            type="checkbox"
            class="switch"
            [checked]="state().active"
            (change)="store.toggle()"
          />
        </label>
        <label class="row">
          <span class="text">
            <span class="title">{{ 'Sleep once every agent is done' | t }}</span>
            <span class="details">{{ 'After two minutes without an agent at work.' | t }}</span>
          </span>
          <input
            type="checkbox"
            class="switch"
            [checked]="state().options.sleepWhenDone"
            (change)="change({ sleepWhenDone: $any($event.target).checked })"
          />
        </label>
        <label class="row">
          <span class="text">
            <span class="title">{{ 'Low power' | t }}</span>
            <span class="details">{{
              'Turns the screen off and locks the computer as it stays awake, and calms the interface.'
                | t
            }}</span>
          </span>
          <input
            type="checkbox"
            class="switch"
            [checked]="state().options.lowPower"
            (change)="change({ lowPower: $any($event.target).checked })"
          />
        </label>
        <div class="actions">
          @if (state().sleepsAt > 0) {
            <button type="button" (click)="change({ sleepWhenDone: false })">
              <app-icon name="close" [size]="14" />
              {{ 'Do not sleep' | t }}
            </button>
          }
          <button type="button" (click)="rest()">
            <app-icon name="moon" [size]="14" />
            {{ 'Turn the screen off now' | t }}
          </button>
        </div>
      }
    </section>
  `,
  styleUrl: '../workspace-shell/attention-panel.css',
  styles: `
    .panel {
      width: 340px;
    }
    .summary {
      margin: 0;
      padding: 0 var(--space-5) var(--space-4);
      color: var(--color-text-muted);
    }
    .summary.countdown {
      color: var(--color-status-waiting);
      font-weight: 600;
      font-variant-numeric: tabular-nums;
    }
    .row {
      display: flex;
      align-items: center;
      gap: var(--space-5);
      padding: var(--space-4) var(--space-5);
      cursor: pointer;
    }
    .row .details {
      white-space: normal;
    }
    .actions {
      display: flex;
      gap: var(--space-3);
      padding: var(--space-3) var(--space-3) var(--space-4);
      border-top: 1px solid var(--color-border);
    }
    .actions button {
      width: auto;
      padding: var(--space-3) var(--space-4);
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
    .actions button:hover {
      color: var(--color-text-strong);
    }
  `,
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
      return 'The computer sleeps as usual.';
    }
    if (state.sleepsAt > 0) {
      return 'Every agent is done: the computer sleeps in {time}.';
    }
    if (state.workingAgents === 0) {
      return 'Awake, no agent at work.';
    }
    return state.workingAgents === 1 ? 'Awake, 1 agent at work.' : 'Awake, {count} agents at work.';
  });

  protected change(change: Partial<Options>): void {
    void this.store.setOptions({ ...this.state().options, ...change });
  }

  protected rest(): void {
    this.closed.emit();
    void this.store.restScreen();
  }
}

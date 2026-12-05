import { Component, computed, effect, inject, signal } from '@angular/core';
import { CoffeeCup } from '@shared/coffee-cup';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { sleepCountdown } from './sleep-countdown';
import { StayAwakePanel } from './stay-awake-panel';
import { StayAwakeStore } from './stay-awake-store';

const COUNTDOWN_TICK_MILLISECONDS = 1000;

/**
 * The cup in the corner of the status bar: steaming while the computer stays
 * awake. A click shows the options, a right click switches it on or off.
 */
@Component({
  selector: 'app-stay-awake-button',
  imports: [CoffeeCup, StayAwakePanel, TranslatePipe],
  template: `
    <button
      type="button"
      class="cup"
      [class.active]="store.active()"
      [attr.aria-expanded]="open()"
      [attr.aria-label]="'Stay awake' | t"
      [title]="title()"
      (click)="open.set(!open())"
      (contextmenu)="toggle($event)"
    >
      @if (store.countingDown()) {
        <span class="countdown">{{ countdown() }}</span>
      }
      <app-coffee-cup [hot]="store.active()" [slow]="store.lowPower()" />
    </button>
    <!-- The panel loads on first use: it is not needed to start. -->
    @if (open()) {
      @defer {
        <app-stay-awake-panel [now]="now()" (closed)="open.set(false)" />
      }
    }
  `,
  styles: `
    :host {
      display: inline-flex;
    }
    .cup {
      display: inline-flex;
      align-items: center;
      gap: var(--space-3);
      height: var(--status-item-height, 22px);
      padding: 0 var(--space-3);
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      cursor: pointer;
    }
    .cup:hover {
      background: var(--color-hover);
    }
    .countdown {
      color: var(--color-status-waiting);
      font-weight: 600;
      font-variant-numeric: tabular-nums;
    }
  `,
})
export class StayAwakeButton {
  protected readonly store = inject(StayAwakeStore);
  private readonly i18n = inject(I18nStore);
  protected readonly open = signal(false);
  protected readonly now = signal(Date.now());

  protected readonly countdown = computed(() =>
    sleepCountdown(this.store.state().sleepsAt, this.now()),
  );

  protected readonly title = computed(() =>
    this.i18n.t(
      this.store.active()
        ? 'The computer stays awake (right-click to let it sleep)'
        : 'Keep the computer awake while agents work (right-click to switch on)',
    ),
  );

  constructor() {
    effect((onCleanup) => {
      if (!this.store.countingDown()) {
        return;
      }
      this.now.set(Date.now());
      const timer = setInterval(() => this.now.set(Date.now()), COUNTDOWN_TICK_MILLISECONDS);
      onCleanup(() => clearInterval(timer));
    });
  }

  protected toggle(event: MouseEvent): void {
    event.preventDefault();
    void this.store.toggle();
  }
}

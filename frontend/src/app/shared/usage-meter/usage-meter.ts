import { Component, computed, input } from '@angular/core';
import type { UsagePace } from '../usage-pace';

/** Shares from which a meter warns, then alerts. */
const WARNING_PERCENTAGE = 75;
const DANGER_PERCENTAGE = 90;

/** The color of each pace: green, orange, red. */
const PACE_LEVELS: Record<UsagePace, string> = {
  safe: 'safe',
  tight: 'warning',
  over: 'danger',
};

/** A compact labelled gauge: "5h ▰▰▱ 58%". */
@Component({
  selector: 'app-usage-meter',
  template: `
    <span class="label">{{ label() }}</span>
    <span class="track"><span class="fill" [style.width.%]="clamped()"></span></span>
    <span class="value">{{ rounded() }}%</span>
  `,
  host: {
    '[attr.data-level]': 'level()',
    '[attr.title]': 'detail()',
    role: 'meter',
    '[attr.aria-valuenow]': 'rounded()',
    'aria-valuemin': '0',
    'aria-valuemax': '100',
    '[attr.aria-label]': 'label()',
  },
  styleUrl: './usage-meter.css',
})
export class UsageMeter {
  readonly label = input.required<string>();
  readonly percentage = input.required<number>();
  readonly detail = input('');
  /** Colors the gauge by whether the limit holds at this pace, instead of by its level. */
  readonly pace = input<UsagePace | undefined>(undefined);

  protected readonly clamped = computed(() => Math.min(Math.max(this.percentage(), 0), 100));
  protected readonly rounded = computed(() => Math.round(this.percentage()));
  protected readonly level = computed(() => {
    const pace = this.pace();
    if (pace) {
      return PACE_LEVELS[pace];
    }
    const value = this.percentage();
    return value >= DANGER_PERCENTAGE
      ? 'danger'
      : value >= WARNING_PERCENTAGE
        ? 'warning'
        : 'normal';
  });
}

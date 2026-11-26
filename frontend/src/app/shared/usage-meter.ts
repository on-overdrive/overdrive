import { Component, computed, input } from '@angular/core';

/** Shares from which a meter warns, then alerts. */
const WARNING_PERCENTAGE = 75;
const DANGER_PERCENTAGE = 90;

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
  styles: `
    :host {
      display: inline-flex;
      align-items: center;
      gap: var(--space-3);
      color: var(--color-text-muted);
      font-size: var(--text-xs);
      white-space: nowrap;
    }
    .label {
      font-weight: 600;
    }
    .track {
      width: 44px;
      height: 4px;
      overflow: hidden;
      border-radius: 2px;
      background: var(--color-border);
    }
    .fill {
      display: block;
      height: 100%;
      background: var(--color-accent);
    }
    :host([data-level='warning']) .fill {
      background: var(--color-warning);
    }
    :host([data-level='danger']) .fill {
      background: var(--color-danger);
    }
    :host([data-level='danger']) .value {
      color: var(--color-danger);
      font-weight: 600;
    }
    .value {
      font-variant-numeric: tabular-nums;
    }
  `,
})
export class UsageMeter {
  readonly label = input.required<string>();
  readonly percentage = input.required<number>();
  readonly detail = input('');

  protected readonly clamped = computed(() => Math.min(Math.max(this.percentage(), 0), 100));
  protected readonly rounded = computed(() => Math.round(this.percentage()));
  protected readonly level = computed(() => {
    const value = this.percentage();
    return value >= DANGER_PERCENTAGE
      ? 'danger'
      : value >= WARNING_PERCENTAGE
        ? 'warning'
        : 'normal';
  });
}

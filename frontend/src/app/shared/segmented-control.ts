import { Component, input, model } from '@angular/core';
import { Icon, type IconName } from './icon';
import { TranslatePipe } from './i18n/translate-pipe';

/** An option of a segmented control. */
export interface SegmentOption<Value extends string> {
  value: Value;
  label: string;
  icon?: IconName;
}

/** A compact group of mutually exclusive buttons. */
@Component({
  selector: 'app-segmented-control',
  imports: [TranslatePipe, Icon],
  template: `
    <div role="radiogroup">
      @for (option of options(); track option.value) {
        <button
          type="button"
          role="radio"
          [attr.aria-checked]="option.value === value()"
          [attr.aria-label]="option.label | t"
          [title]="compact() && option.value !== value() ? (option.label | t) : ''"
          (click)="value.set(option.value)"
        >
          @if (option.icon) {
            <app-icon [name]="option.icon" [size]="14" />
          }
          @if (!compact() || !option.icon || option.value === value()) {
            {{ option.label | t }}
          }
        </button>
      }
    </div>
  `,
  styles: `
    [role='radiogroup'] {
      display: inline-flex;
      padding: 2px;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-background);
    }
    button {
      display: inline-flex;
      align-items: center;
      gap: var(--space-3);
      height: 24px;
      padding: 0 var(--space-4);
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      white-space: nowrap;
      cursor: pointer;
    }
    button[aria-checked='true'] {
      background: var(--color-surface);
      box-shadow: var(--shadow-raised);
      color: var(--color-text-strong);
    }
  `,
})
export class SegmentedControl<Value extends string> {
  readonly options = input.required<SegmentOption<Value>[]>();
  readonly value = model.required<Value>();
  /** Only the chosen option shows its label; the others show their icon. */
  readonly compact = input(false);
}

import { Component, input, output } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** An entry of a picker: what it is, and a hint below it. */
export interface PickerOption {
  label: string;
  detail?: string;
}

/**
 * A choice the chat offers in place of a menu of the agent's terminal, such
 * as the conversations /resume goes back to.
 */
@Component({
  selector: 'app-chat-picker',
  imports: [TranslatePipe],
  host: { '(keydown.escape)': 'cancelled.emit()' },
  template: `
    <div class="card">
      <p class="title">{{ title() | t }}</p>
      <div class="options">
        @for (option of options(); track $index) {
          <button type="button" class="option" (click)="chosen.emit($index)">
            <span class="label">{{ option.label }}</span>
            @if (option.detail) {
              <span class="detail">{{ option.detail }}</span>
            }
          </button>
        } @empty {
          <p class="empty">{{ emptyText() | t }}</p>
        }
      </div>
      <button type="button" class="button small cancel" (click)="cancelled.emit()">
        {{ cancelLabel() | t }}
      </button>
    </div>
  `,
  styles: `
    .card {
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
      padding: var(--space-6);
      border: 1px solid var(--color-border-strong);
      border-radius: 14px;
      background: var(--color-surface);
    }
    .title {
      margin: 0;
      color: var(--color-text-strong);
      font-size: var(--text-md);
      font-weight: 500;
    }
    .options {
      display: flex;
      flex-direction: column;
      gap: var(--space-2);
      max-height: 320px;
      overflow-y: auto;
    }
    .option {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
      padding: var(--space-4);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: none;
      color: inherit;
      text-align: left;
      cursor: pointer;
    }
    .option:hover,
    .option:focus-visible {
      background: var(--color-hover);
    }
    .label {
      overflow: hidden;
      color: var(--color-text-strong);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .detail,
    .empty {
      margin: 0;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    .cancel {
      align-self: flex-end;
    }
  `,
})
export class ChatPicker {
  readonly title = input.required<string>();
  readonly options = input.required<readonly PickerOption[]>();
  readonly emptyText = input.required<string>();
  readonly cancelLabel = input('Cancel');
  readonly chosen = output<number>();
  readonly cancelled = output();
}

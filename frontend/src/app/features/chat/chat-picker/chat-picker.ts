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
  host: { '(keydown.escape)': '$event.preventDefault(); cancelled.emit()' },
  templateUrl: './chat-picker.html',
  styleUrl: './chat-picker.css',
})
export class ChatPicker {
  readonly title = input.required<string>();
  readonly options = input.required<readonly PickerOption[]>();
  readonly emptyText = input.required<string>();
  readonly cancelLabel = input('Cancel');
  readonly chosen = output<number>();
  readonly cancelled = output();
}

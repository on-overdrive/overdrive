import { Component, computed, input } from '@angular/core';
import { formatShortcut } from '@core/shortcuts/shortcut-format';

/** Shows a keyboard shortcut such as "⌘K". */
@Component({
  selector: 'app-keyboard-hint',
  template: `@for (key of keys(); track $index) {
    <kbd>{{ key }}</kbd>
  }`,
  styleUrl: './keyboard-hint.css',
})
export class KeyboardHint {
  readonly shortcut = input.required<string>();
  protected readonly keys = computed(() => formatShortcut(this.shortcut()));
}

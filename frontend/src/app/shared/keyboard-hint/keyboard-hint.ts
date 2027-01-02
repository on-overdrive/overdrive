import { Component, computed, inject, input } from '@angular/core';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { formatShortcut } from '@core/shortcuts/shortcut-format';

/**
 * Shows a keyboard shortcut such as "⌘K": one that is given, or the one of a
 * command, as the user set it, and nothing when it has none.
 */
@Component({
  selector: 'app-keyboard-hint',
  template: `@for (key of keys(); track $index) {
    <kbd>{{ key }}</kbd>
  }`,
  styleUrl: './keyboard-hint.css',
})
export class KeyboardHint {
  readonly shortcut = input('');
  readonly command = input('');

  private readonly registry = inject(CommandRegistry);
  protected readonly keys = computed(() => {
    const shortcut = this.shortcut() || this.registry.findAvailable(this.command())?.shortcut;
    return shortcut ? formatShortcut(shortcut) : [];
  });
}

import { Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { shortcutOf } from '@core/shortcuts/shortcut-format';
import { IconButton } from '@shared/icon-button/icon-button';
import { KeyboardHint } from '@shared/keyboard-hint/keyboard-hint';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * The commands that come with a shortcut, each one changeable or turned off
 * on this computer, such as to leave Ctrl+B to the agents in the terminals.
 */
@Component({
  selector: 'app-keyboard-shortcut-settings',
  imports: [TranslatePipe, IconButton, KeyboardHint],
  templateUrl: './keyboard-shortcut-settings.html',
  styleUrl: '../settings-card.css',
  styles: `
    .card + .card-title {
      margin-top: var(--space-8);
    }
    .controls {
      display: flex;
      align-items: center;
      gap: var(--space-2);
    }
  `,
})
export class KeyboardShortcutSettings {
  protected readonly registry = inject(CommandRegistry);
  /** The command whose new shortcut the next keys make. */
  protected readonly recording = signal<string | undefined>(undefined);
  protected readonly groups = computed(() => {
    const changeable = this.registry
      .commands()
      .filter((command) => this.registry.defaultShortcut(command.identifier));
    const labels = [...new Set(changeable.map((command) => command.group))];
    return labels.map((label) => ({
      label,
      commands: changeable.filter((command) => command.group === label),
    }));
  });

  constructor() {
    // Before the registry, so the keys being recorded run no command.
    const listener = (event: KeyboardEvent) => this.record(event);
    window.addEventListener('keydown', listener, { capture: true });
    inject(DestroyRef).onDestroy(() =>
      window.removeEventListener('keydown', listener, { capture: true }),
    );
  }

  private record(event: KeyboardEvent): void {
    const identifier = this.recording();
    if (!identifier) {
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    if (event.key === 'Escape') {
      this.recording.set(undefined);
      return;
    }
    const shortcut = shortcutOf(event);
    // A key without Ctrl, Alt or Command would be taken from every text field.
    const withModifier = event.ctrlKey || event.metaKey || event.altKey;
    if (!shortcut || !withModifier) {
      return;
    }
    this.registry.changeShortcut(identifier, shortcut);
    this.recording.set(undefined);
  }
}

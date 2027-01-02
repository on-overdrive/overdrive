import { Component, input, output, signal } from '@angular/core';
import type { CustomAgentDefinition } from '@backend/domain';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { isSaveShortcut } from '@shared/save-shortcut';
import { ShortcutPopupTrigger } from '@shared/shortcut-popup-trigger';

/** Splits a command line on spaces, keeping quoted parts together. */
export function splitCommandLine(commandLine: string): string[] {
  const parts = commandLine.match(/"[^"]*"|'[^']*'|\S+/g) ?? [];
  return parts.map((part) => part.replace(/^["']|["']$/g, ''));
}

/** Edits one custom agent: name and launch and resume commands. */
@Component({
  selector: 'app-custom-agent-editor',
  imports: [TranslatePipe, ShortcutPopupTrigger],
  templateUrl: './custom-agent-editor.html',
  styleUrl: './custom-agent-editor.css',
})
export class CustomAgentEditor {
  readonly definition = input<CustomAgentDefinition | undefined>(undefined);
  readonly saved = output<CustomAgentDefinition>();
  readonly cancelled = output<void>();

  protected readonly name = signal('');
  protected readonly command = signal('');
  protected readonly resumeLast = signal('');

  protected saveOnShortcut(event: KeyboardEvent): void {
    if (isSaveShortcut(event)) {
      event.preventDefault();
      // Submitting through the button keeps its disabled state.
      (event.currentTarget as HTMLFormElement)
        .querySelector<HTMLButtonElement>('button[type="submit"]')
        ?.click();
    }
  }

  ngOnInit(): void {
    const definition = this.definition();
    this.name.set(definition?.displayName ?? '');
    this.command.set(definition?.command?.join(' ') ?? '');
    this.resumeLast.set(definition?.resumeLastCommand?.join(' ') ?? '');
  }

  protected submit(): void {
    const name = this.name().trim();
    this.saved.emit({
      identifier:
        this.definition()?.identifier || `custom-${name.toLowerCase().replace(/[^a-z0-9]+/g, '-')}`,
      displayName: name,
      command: splitCommandLine(this.command()),
      resumeCommand: [],
      resumeLastCommand: splitCommandLine(this.resumeLast()),
      source: 'settings',
    });
  }
}

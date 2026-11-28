import { Component, input, output, signal } from '@angular/core';
import type { CustomAgentDefinition } from '@backend/domain';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { isSaveShortcut } from '@shared/save-shortcut';

/** Splits a command line on spaces, keeping quoted parts together. */
export function splitCommandLine(commandLine: string): string[] {
  const parts = commandLine.match(/"[^"]*"|'[^']*'|\S+/g) ?? [];
  return parts.map((part) => part.replace(/^["']|["']$/g, ''));
}

/** Edits one custom agent: name and launch and resume commands. */
@Component({
  selector: 'app-custom-agent-editor',
  imports: [TranslatePipe],
  template: `
    <form (submit)="$event.preventDefault(); submit()" (keydown)="saveOnShortcut($event)">
      <label class="field">
        <span class="field-label">{{ 'Name' | t }}</span>
        <input
          class="text-input"
          [placeholder]="'Aider' | t"
          [value]="name()"
          (input)="name.set($any($event.target).value)"
        />
      </label>
      <label class="field">
        <span class="field-label">{{ 'Command' | t }}</span>
        <input
          class="text-input monospace"
          placeholder="aider --read {contextFile} --message {prompt}"
          [value]="command()"
          (input)="command.set($any($event.target).value)"
        />
        <span class="field-hint"
          >{{ '{contextFile}' }} is replaced by the context of the task, and {{ '{prompt}' }} by the
          prompt of a scheduled task.</span
        >
      </label>
      <label class="field">
        <span class="field-label">{{ 'Resume the last session (optional)' | t }}</span>
        <input
          class="text-input monospace"
          [placeholder]="'aider --restore-chat-history' | t"
          [value]="resumeLast()"
          (input)="resumeLast.set($any($event.target).value)"
        />
      </label>
      <div class="actions">
        <button type="button" class="button" (click)="cancelled.emit()">{{ 'Cancel' | t }}</button>
        <button
          type="submit"
          class="button primary"
          [disabled]="!name().trim() || !command().trim()"
        >
          {{ 'Save' | t }}
        </button>
      </div>
    </form>
  `,
  styles: `
    form {
      display: flex;
      flex-direction: column;
      gap: var(--space-5);
      padding: var(--space-5);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
    }
    .actions {
      display: flex;
      justify-content: flex-end;
      gap: var(--space-4);
    }
  `,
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

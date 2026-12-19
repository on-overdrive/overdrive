import { Component, input, output } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Whether the commands an agent runs stay inside its worktree. */
@Component({
  selector: 'app-agent-sandbox-option',
  imports: [TranslatePipe],
  template: `
    <label>
      <input
        type="checkbox"
        class="switch"
        [checked]="sandboxed()"
        (change)="sandboxedChange.emit($any($event.target).checked)"
      />
      <span class="text">
        <span class="label">{{ 'Sandbox' | t }}</span>
        <span class="hint">{{
          'The commands the agent runs can write only to the worktree, its git repository, temporary folders and package caches, and cannot read your credentials. The agent does not start if the sandbox cannot.'
            | t
        }}</span>
      </span>
    </label>
  `,
  styles: `
    label {
      display: flex;
      align-items: center;
      gap: var(--space-5);
      padding: var(--space-5);
      border-radius: var(--radius-md);
      background: var(--color-background);
      cursor: pointer;
    }
    .text {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
    }
    .label {
      color: var(--color-text-strong);
      font-weight: 500;
    }
    .hint {
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
      line-height: 1.4;
    }
  `,
})
export class AgentSandboxOption {
  readonly sandboxed = input.required<boolean>();
  readonly sandboxedChange = output<boolean>();
}

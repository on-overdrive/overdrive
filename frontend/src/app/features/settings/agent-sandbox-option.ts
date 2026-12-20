import { Component, computed, input, output } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const COMMANDS_HINT =
  'The commands the agent runs can write only to the worktree, its git repository, temporary folders and package caches, and cannot read your credentials. The agent does not start if the sandbox cannot.';
const AGENT_HINT =
  'Experimental on Windows. The agent and its commands can write only to the worktree, its git repository, the configuration of the agent, a temporary folder and package caches. They can still read your files, credentials included, and use the network. The agent does not start if the sandbox cannot; the first start can take a minute.';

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
        <span class="hint">{{ hint() | t }}</span>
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
  /** Whether the sandbox holds the whole agent, limiting only where it writes. */
  readonly confinesAgent = input(false);
  readonly sandboxedChange = output<boolean>();

  protected readonly hint = computed(() => (this.confinesAgent() ? AGENT_HINT : COMMANDS_HINT));
}

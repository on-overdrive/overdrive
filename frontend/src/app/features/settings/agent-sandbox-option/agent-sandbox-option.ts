import { Component, computed, input, output } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const COMMANDS_HINT =
  'Experimental, for Claude Code only. The commands it runs can write only to the worktree, its git repository, temporary folders and package caches, and cannot read your credentials. The agent does not start if the sandbox cannot.';
const AGENT_HINT =
  'Experimental, for Claude Code only. The agent and its commands can write only to the worktree, its git repository, the configuration of the agent, a temporary folder and package caches. They can still read your files, credentials included, and use the network. The agent does not start if the sandbox cannot; the first start can take a minute.';

/** Whether the commands an agent runs stay inside its worktree. */
@Component({
  selector: 'app-agent-sandbox-option',
  imports: [TranslatePipe],
  templateUrl: './agent-sandbox-option.html',
  styleUrl: './agent-sandbox-option.css',
})
export class AgentSandboxOption {
  readonly sandboxed = input.required<boolean>();
  /** Whether the sandbox holds the whole agent, limiting only where it writes. */
  readonly confinesAgent = input(false);
  readonly sandboxedChange = output<boolean>();

  protected readonly hint = computed(() => (this.confinesAgent() ? AGENT_HINT : COMMANDS_HINT));
}

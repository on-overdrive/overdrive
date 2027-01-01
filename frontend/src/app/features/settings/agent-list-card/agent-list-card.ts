import { Component, computed, inject, input, output } from '@angular/core';
import type { Available, CLIUpdate } from '@backend/features/agents';
import { AgentUpdatesStore } from '@features/agent-updates/agent-updates-store';
import { AgentIcon } from '@shared/agent-icon/agent-icon';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Where an agent stands with its releases, a text of the interface. */
export function versionStatus(update: CLIUpdate): string {
  if (update.updateAvailable) {
    return '{version} is available';
  }
  return update.latestVersion ? 'Up to date' : 'Latest version unknown';
}

/**
 * The built-in agents, one row each with its version and its update; a click
 * opens the settings of the agent.
 */
@Component({
  selector: 'app-agent-list-card',
  imports: [TranslatePipe, AgentIcon, Icon],
  templateUrl: './agent-list-card.html',
  styleUrls: ['../settings-card.css', './agent-list-card.css'],
})
export class AgentListCard {
  readonly agents = input.required<Available[]>();
  readonly opened = output<Available>();
  protected readonly updates = inject(AgentUpdatesStore);
  private readonly byAgent = computed(
    () => new Map(this.updates.updates().map((update) => [update.identifier, update])),
  );

  protected updateOf(agent: Available): CLIUpdate | undefined {
    return this.byAgent().get(agent.identifier);
  }

  protected readonly status = versionStatus;
}

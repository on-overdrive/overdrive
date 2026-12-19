import { Component, computed, inject, signal } from '@angular/core';
import {
  Service as AgentsService,
  type Catalog,
  type ConfigurationFile,
  type Options,
} from '@backend/features/agents';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { AgentsStore } from '@core/workspace/agents-store';
import { AgentOptionsCard } from './agent-options-card';
import { BranchAgentCard } from './branch-agent-card';
import { DefaultAgentCard } from './default-agent-card';
import { AgentUpdatesCard } from './agent-updates-card';
import { ClaudeAccountsCard } from './claude-accounts-card';
import { CustomAgentSettings } from './custom-agent-settings';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** How each built-in agent starts, then the agents the user declares. */
@Component({
  selector: 'app-agent-settings',
  imports: [
    TranslatePipe,
    DefaultAgentCard,
    AgentUpdatesCard,
    ClaudeAccountsCard,
    BranchAgentCard,
    AgentOptionsCard,
    CustomAgentSettings,
  ],
  template: `
    <app-default-agent-card />
    <app-agent-updates-card />
    <app-claude-accounts-card />
    <app-branch-agent-card />
    @for (agent of builtIn(); track agent.identifier) {
      <app-agent-options-card
        [agent]="agent"
        [catalog]="catalogs()[agent.identifier]!"
        [options]="options()[agent.identifier]"
        [configurationFiles]="configurationFiles()[agent.identifier] ?? []"
        (configurationCreated)="loadConfigurationFiles()"
      />
    }
    <section>
      <h3>{{ 'Custom agents' | t }}</h3>
      <p class="muted">{{ 'Any other command line agent, run in a terminal' | t }}</p>
      <app-custom-agent-settings />
    </section>
  `,
  styleUrl: './settings-section.css',
  styles: `
    :host {
      gap: var(--space-6);
    }
    section {
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
      margin-top: var(--space-4);
    }
  `,
})
export class AgentSettings {
  private readonly agents = inject(AgentsStore);
  protected readonly catalogs = signal<Record<string, Catalog | undefined>>({});
  protected readonly options = signal<Record<string, Options | undefined>>({});
  protected readonly configurationFiles = signal<
    Record<string, ConfigurationFile[] | null | undefined>
  >({});
  protected readonly builtIn = computed(() =>
    this.agents.providers().filter((agent) => this.catalogs()[agent.identifier] !== undefined),
  );

  constructor() {
    if (inDesktopHost()) {
      void AgentsService.Catalogs().then((catalogs) => this.catalogs.set(catalogs ?? {}));
      void AgentsService.Options().then((options) => this.options.set(options ?? {}));
      this.loadConfigurationFiles();
    }
  }

  protected loadConfigurationFiles(): void {
    void AgentsService.ConfigurationFiles().then((files) =>
      this.configurationFiles.set(files ?? {}),
    );
  }
}

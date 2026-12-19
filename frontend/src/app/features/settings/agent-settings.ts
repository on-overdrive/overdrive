import { Component, computed, inject, signal } from '@angular/core';
import {
  Service as AgentsService,
  type Catalog,
  type ConfigurationFile,
  type Options,
} from '@backend/features/agents';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { AgentsStore } from '@core/workspace/agents-store';
import { AgentDetail } from './agent-detail';
import { AgentListCard } from './agent-list-card';
import { BranchAgentCard } from './branch-agent-card';
import { DefaultAgentCard } from './default-agent-card';
import { CustomAgentSettings } from './custom-agent-settings';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * What all agents share, the list of the built-in agents and the agents the
 * user declares; a built-in agent opens its own settings in the page.
 */
@Component({
  selector: 'app-agent-settings',
  imports: [
    TranslatePipe,
    DefaultAgentCard,
    BranchAgentCard,
    AgentListCard,
    AgentDetail,
    CustomAgentSettings,
  ],
  template: `
    @if (opened(); as agent) {
      <app-agent-detail
        [agent]="agent"
        [catalog]="catalogs()[agent.identifier]!"
        [options]="options()[agent.identifier]"
        [configurationFiles]="configurationFiles()[agent.identifier] ?? []"
        (closed)="openedIdentifier.set('')"
        (configurationCreated)="loadConfigurationFiles()"
      />
    } @else {
      <app-default-agent-card />
      <app-branch-agent-card />
      <app-agent-list-card
        [agents]="builtIn()"
        (opened)="openedIdentifier.set($event.identifier)"
      />
      <section>
        <h3>{{ 'Custom agents' | t }}</h3>
        <p class="muted">{{ 'Any other command line agent, run in a terminal' | t }}</p>
        <app-custom-agent-settings />
      </section>
    }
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
  /** The built-in agent whose settings are open; empty for the list. */
  protected readonly openedIdentifier = signal('');
  protected readonly opened = computed(() =>
    this.builtIn().find((agent) => agent.identifier === this.openedIdentifier()),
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

import { Component, computed, effect, inject, signal } from '@angular/core';
import {
  Service as AgentsService,
  type Catalog,
  type ConfigurationFile,
  type Options,
} from '@backend/features/agents';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { AgentsStore } from '@core/workspace/agents-store';
import { ClaudeAccountsStore } from '@core/workspace/claude-accounts-store';
import { AgentDetail } from '../agent-detail/agent-detail';
import { AgentListCard } from '../agent-list-card/agent-list-card';
import { BranchAgentCard } from '../branch-agent-card/branch-agent-card';
import { DefaultAgentCard } from '../default-agent-card/default-agent-card';
import { CustomAgentSettings } from '../custom-agent-settings/custom-agent-settings';

/**
 * What all agents share, the list of the built-in agents and the agents the
 * user declares; a built-in agent opens its own settings in the page.
 */
@Component({
  selector: 'app-agent-settings',
  imports: [DefaultAgentCard, BranchAgentCard, AgentListCard, AgentDetail, CustomAgentSettings],
  templateUrl: './agent-settings.html',
  styleUrl: '../settings-section.css',
  styles: `
    :host {
      gap: var(--space-6);
    }
  `,
})
export class AgentSettings {
  private readonly agents = inject(AgentsStore);
  private readonly claudeAccounts = inject(ClaudeAccountsStore);
  /** The folder the configuration files of Claude Code are in. */
  private readonly claudeDirectory = computed(
    () => this.claudeAccounts.defaultAccount()?.directory,
  );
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
      // Another default Claude account has its own configuration files.
      effect(() => {
        this.claudeDirectory();
        this.loadConfigurationFiles();
      });
    }
  }

  protected loadConfigurationFiles(): void {
    void AgentsService.ConfigurationFiles().then((files) =>
      this.configurationFiles.set(files ?? {}),
    );
  }
}

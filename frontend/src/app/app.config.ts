import { ApplicationConfig, inject, provideBrowserGlobalErrorListeners } from '@angular/core';
import { PLUGIN_AGENT_TABS, type PluginAgentTabs } from '@core/plugins/plugin-agent-tabs';
import { AgentsStore } from '@core/workspace/agents-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';

export const appConfig: ApplicationConfig = {
  providers: [
    provideBrowserGlobalErrorListeners(),
    {
      provide: PLUGIN_AGENT_TABS,
      useFactory: (): PluginAgentTabs => {
        const layouts = inject(LayoutsStore);
        const terminalStates = inject(TerminalStatesStore);
        const agents = inject(AgentsStore);
        return {
          open: (taskId, providerIdentifier) =>
            layouts.openAgentTab(
              taskId,
              agents.displayName(providerIdentifier),
              providerIdentifier,
            ),
          started: async (terminalId) => {
            await terminalStates.refresh(terminalId);
          },
          close: (taskId, terminalId) => layouts.close(taskId, terminalId),
        };
      },
    },
  ],
};

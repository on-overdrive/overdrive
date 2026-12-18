import { InjectionToken } from '@angular/core';

/** The agent tabs a plugin starts agents in; the layout feature provides them. */
export interface PluginAgentTabs {
  /** Opens a tab for a new agent of a task and returns its terminal. */
  open(taskId: string, providerIdentifier: string): Promise<string>;
  /** Shows the agent once its terminal runs. */
  started(terminalId: string): Promise<void>;
  /** Removes the tab of an agent that did not start. */
  close(taskId: string, terminalId: string): void;
}

export const PLUGIN_AGENT_TABS = new InjectionToken<PluginAgentTabs>('PluginAgentTabs');

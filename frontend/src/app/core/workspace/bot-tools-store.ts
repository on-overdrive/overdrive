import { Injectable, signal } from '@angular/core';
import { givesServer, withServer, type BotServerChoice } from './bot-server-choices';

/** What a bot is given besides its name and face. */
export interface BotCapabilities {
  model: string;
  effort: string;
  /** The context profile; empty for none. */
  profileIdentifier: string;
  servers: BotServerChoice[];
  /** The tools of Overdrive the bot leaves out. */
  leftOutOverdriveTools: string[];
}

/** What a bot has when nothing was set. */
export const NO_CAPABILITIES: BotCapabilities = {
  model: '',
  effort: '',
  profileIdentifier: '',
  servers: [],
  leftOutOverdriveTools: [],
};

/** The agents that take a server without some of its tools. */
const AGENTS_LEAVING_TOOLS_OUT = new Set(['claude-code', 'codex', 'opencode']);

/**
 * The capabilities of the bots.
 *
 * TEMPORARY: kept in memory until the backend of Bots v2 is ready, whose API
 * replaces every method below.
 */
@Injectable({ providedIn: 'root' })
export class BotToolsStore {
  private readonly all = signal<Record<string, BotCapabilities>>({});

  capabilitiesOf(botId: string): BotCapabilities {
    return this.all()[botId] ?? NO_CAPABILITIES;
  }

  async save(botId: string, capabilities: BotCapabilities): Promise<void> {
    this.all.update((all) => ({ ...all, [botId]: capabilities }));
  }

  /** Whether the bot gets a server; reads the signal, so a template follows it. */
  gets(botId: string, serverId: string): boolean {
    return givesServer(this.capabilitiesOf(botId).servers, serverId);
  }

  async setServer(botId: string, serverId: string, given: boolean): Promise<void> {
    const capabilities = this.capabilitiesOf(botId);
    await this.save(botId, {
      ...capabilities,
      servers: withServer(capabilities.servers, serverId, given),
    });
  }

  /** Whether an agent can leave a tool of an MCP server out. */
  canLeaveToolOut(agentIdentifier: string): boolean {
    return AGENTS_LEAVING_TOOLS_OUT.has(agentIdentifier);
  }
}

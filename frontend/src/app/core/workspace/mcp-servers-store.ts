import { Injectable, signal } from '@angular/core';
import { Service as McpService, Transport, type Server } from '@backend/features/mcpservers';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** A tool an MCP server offers. */
export interface McpTool {
  name: string;
  description: string;
}

/** What the last test of a server found. */
export interface McpCheck {
  tools: McpTool[];
  /** When it was checked, as an ISO date. */
  checkedAt: string;
  /** Why the connection failed; empty when it worked. */
  error: string;
}

/** An MCP server of the library. */
export interface McpServer {
  id: string;
  name: string;
  transport: 'stdio' | 'http';
  command: string;
  arguments: string[];
  /** Variables given to a local command. */
  environment: Record<string, string>;
  url: string;
  /** Headers sent to an HTTP server. */
  headers: Record<string, string>;
  /** When off, no bot gets the server. */
  enabled: boolean;
  check?: McpCheck;
}

/** What the user fills in to add or change a server. */
export type McpServerDraft = Omit<McpServer, 'id' | 'enabled' | 'check'> & { id?: string };

function fromBackend(server: Server): McpServer {
  return {
    id: server.id,
    name: server.name,
    transport: server.transport === Transport.TransportHTTP ? 'http' : 'stdio',
    command: server.command,
    arguments: server.arguments ?? [],
    environment: (server.environment ?? {}) as Record<string, string>,
    url: server.url,
    headers: (server.headers ?? {}) as Record<string, string>,
    enabled: server.enabled,
    check: server.check
      ? {
          tools: server.check.tools ?? [],
          checkedAt: server.check.checkedAt,
          error: server.check.error,
        }
      : undefined,
  };
}

/** The MCP servers of the library. */
@Injectable({ providedIn: 'root' })
export class McpServersStore {
  readonly servers = signal<McpServer[]>([]);

  constructor() {
    void this.refresh();
  }

  async refresh(): Promise<void> {
    if (inDesktopHost()) {
      this.servers.set(((await McpService.List()) ?? []).map(fromBackend));
    }
  }

  find(serverId: string): McpServer | undefined {
    return this.servers().find((server) => server.id === serverId);
  }

  async save(draft: McpServerDraft): Promise<McpServer> {
    const existing = draft.id ? this.find(draft.id) : undefined;
    const saved = await McpService.Save({
      id: existing?.id ?? '',
      name: draft.name,
      transport: draft.transport === 'http' ? Transport.TransportHTTP : Transport.TransportStdio,
      command: draft.command,
      arguments: draft.arguments,
      environment: draft.environment,
      url: draft.url,
      headers: draft.headers,
      enabled: existing?.enabled ?? true,
      check: null,
    });
    await this.refresh();
    return fromBackend(saved);
  }

  async remove(serverId: string): Promise<void> {
    await McpService.Delete(serverId);
    await this.refresh();
  }

  async setEnabled(serverId: string, enabled: boolean): Promise<void> {
    await McpService.SetEnabled(serverId, enabled);
    await this.refresh();
  }

  /** Connects to the server and keeps the tools it lists. */
  async test(serverId: string): Promise<void> {
    await McpService.Test(serverId);
    await this.refresh();
  }

  /** Adds the servers declared in Claude Code; returns how many are new. */
  async importFromClaudeCode(): Promise<number> {
    const added = (await McpService.ImportFromClaudeCode()) ?? [];
    await this.refresh();
    return added.length;
  }
}

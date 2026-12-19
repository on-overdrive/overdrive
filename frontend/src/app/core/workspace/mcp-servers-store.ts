import { Injectable, signal } from '@angular/core';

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

const FAKE_TOOLS: McpTool[] = [
  { name: 'search', description: 'Searches what the server knows' },
  { name: 'read', description: 'Reads one item by its identifier' },
  { name: 'create', description: 'Creates an item' },
  { name: 'delete', description: 'Deletes an item' },
];

/**
 * The MCP servers of the library.
 *
 * TEMPORARY: kept in memory until the backend of Bots v2 is ready, whose API
 * replaces every method below.
 */
@Injectable({ providedIn: 'root' })
export class McpServersStore {
  readonly servers = signal<McpServer[]>([
    {
      id: 'github',
      name: 'github',
      transport: 'stdio',
      command: 'npx',
      arguments: ['-y', '@modelcontextprotocol/server-github'],
      environment: {},
      url: '',
      headers: {},
      enabled: true,
      check: { tools: FAKE_TOOLS, checkedAt: new Date().toISOString(), error: '' },
    },
    {
      id: 'docs',
      name: 'docs',
      transport: 'http',
      command: '',
      arguments: [],
      environment: {},
      url: 'https://docs.example.com/mcp',
      headers: {},
      enabled: true,
    },
  ]);

  find(serverId: string): McpServer | undefined {
    return this.servers().find((server) => server.id === serverId);
  }

  async save(draft: McpServerDraft): Promise<McpServer> {
    const existing = draft.id ? this.find(draft.id) : undefined;
    const saved: McpServer = {
      ...draft,
      id: existing?.id ?? `${draft.name}-${Date.now()}`,
      enabled: existing?.enabled ?? true,
      check: existing?.check,
    };
    this.servers.update((servers) =>
      existing
        ? servers.map((server) => (server.id === saved.id ? saved : server))
        : [...servers, saved],
    );
    return saved;
  }

  async remove(serverId: string): Promise<void> {
    this.servers.update((servers) => servers.filter((server) => server.id !== serverId));
  }

  async setEnabled(serverId: string, enabled: boolean): Promise<void> {
    this.servers.update((servers) =>
      servers.map((server) => (server.id === serverId ? { ...server, enabled } : server)),
    );
  }

  /** Connects to the server and keeps the tools it lists. */
  async test(serverId: string): Promise<void> {
    await new Promise((resolve) => setTimeout(resolve, 600));
    const check: McpCheck = { tools: FAKE_TOOLS, checkedAt: new Date().toISOString(), error: '' };
    this.servers.update((servers) =>
      servers.map((server) => (server.id === serverId ? { ...server, check } : server)),
    );
  }

  /** Adds the servers declared in Claude Code; returns how many are new. */
  async importFromClaudeCode(): Promise<number> {
    return 0;
  }
}

import { Injectable, signal } from '@angular/core';
import {
  Service as SSHService,
  type AccessRequest,
  type Connection,
  type Decision,
  type Grant,
  type Tunnel,
} from '@backend/features/sshconnections';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/**
 * The zero time of Go, sent for the creation date of a connection, which the
 * backend sets itself: an empty text does not decode as a time.
 */
const UNSET_TIME = '0001-01-01T00:00:00Z';

/** A connection as the editor fills it, before it is saved. */
export type ConnectionDraft = Pick<
  Connection,
  'id' | 'name' | 'host' | 'user' | 'port' | 'identityFile' | 'description'
>;

/**
 * The SSH connections, the requests of agents to use them, the grants that
 * spare the user a question, and the open tunnels.
 */
@Injectable({ providedIn: 'root' })
export class SSHConnectionsStore {
  readonly connections = signal<Connection[]>([]);
  readonly requests = signal<AccessRequest[]>([]);
  readonly grants = signal<Grant[]>([]);
  readonly tunnels = signal<Tunnel[]>([]);

  constructor() {
    void this.refresh();
    onRuntimeEvent('ssh:access-requested', () => void this.refreshRequests());
    onRuntimeEvent('ssh:access-decided', () => void this.refreshRequests());
    onRuntimeEvent('ssh:tunnels-changed', () => void this.refreshTunnels());
  }

  async refresh(): Promise<void> {
    await Promise.all([
      this.refreshConnections(),
      this.refreshRequests(),
      this.refreshGrants(),
      this.refreshTunnels(),
    ]);
  }

  async save(draft: ConnectionDraft): Promise<Connection> {
    const saved = await SSHService.SaveConnection(connectionToSave(draft));
    await this.refreshConnections();
    return saved;
  }

  async delete(connectionId: string): Promise<void> {
    await SSHService.DeleteConnection(connectionId);
    await Promise.all([this.refreshConnections(), this.refreshGrants()]);
  }

  /** Connects to the host; rejects with what ssh said when it fails. */
  async test(connectionId: string): Promise<void> {
    await SSHService.TestConnection(connectionId);
  }

  /** Opens an interactive session to the host in a new terminal. */
  async openSession(connectionId: string, terminalId: string): Promise<void> {
    await SSHService.OpenSession(connectionId, terminalId);
  }

  /** Where choosing a key file starts. */
  keysDirectory(): Promise<string> {
    return inDesktopHost() ? SSHService.KeysDirectory() : Promise.resolve('');
  }

  async decide(requestId: string, decision: Decision): Promise<void> {
    // The request leaves the list at once; the event confirms it.
    this.requests.update((requests) => requests.filter((request) => request.id !== requestId));
    await SSHService.Decide(requestId, decision);
    await this.refreshGrants();
  }

  async revoke(grantId: string): Promise<void> {
    await SSHService.RevokeGrant(grantId);
    await this.refreshGrants();
  }

  async closeTunnel(tunnelId: string): Promise<void> {
    await SSHService.CloseTunnel(tunnelId);
    await this.refreshTunnels();
  }

  private async refreshConnections(): Promise<void> {
    if (inDesktopHost()) {
      this.connections.set((await SSHService.Connections()) ?? []);
    }
  }

  private async refreshRequests(): Promise<void> {
    if (inDesktopHost()) {
      this.requests.set((await SSHService.PendingRequests()) ?? []);
    }
  }

  async refreshGrants(): Promise<void> {
    if (inDesktopHost()) {
      this.grants.set((await SSHService.Grants()) ?? []);
    }
  }

  private async refreshTunnels(): Promise<void> {
    if (inDesktopHost()) {
      this.tunnels.set((await SSHService.Tunnels()) ?? []);
    }
  }
}

/** The connection the backend saves from a draft. */
export function connectionToSave(draft: ConnectionDraft): Connection {
  return { ...draft, createdAt: UNSET_TIME };
}

import { Injectable, signal } from '@angular/core';
import {
  Authentication,
  Service as SSHService,
  type AccessRequest,
  type Connection,
  type Decision,
  type Grant,
  type Tunnel,
} from '@backend/features/sshconnections';
import { readFailure } from '@core/runtime/failure';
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
  'id' | 'name' | 'host' | 'user' | 'port' | 'identityFile' | 'authentication' | 'description'
>;

/** The last test of a saved connection, since launch. */
export interface ConnectionCheck {
  state: 'checking' | 'passed' | 'failed';
  /** What failed, for a failed test. */
  message: string;
}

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
  /** The last test of each saved connection, by identifier. */
  readonly checks = signal<Record<string, ConnectionCheck>>({});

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

  async save(draft: ConnectionDraft, password = ''): Promise<Connection> {
    const saved = await SSHService.SaveConnection(connectionToSave(draft), password);
    await this.refreshConnections();
    return saved;
  }

  async delete(connectionId: string): Promise<void> {
    await SSHService.DeleteConnection(connectionId);
    await Promise.all([this.refreshConnections(), this.refreshGrants()]);
  }

  /**
   * Connects to the host; rejects with what ssh said when it fails. With a key,
   * the password is its passphrase.
   */
  async test(connectionId: string, password = ''): Promise<void> {
    this.note(connectionId, { state: 'checking', message: '' });
    try {
      await SSHService.TestConnection(connectionId, password);
      this.note(connectionId, { state: 'passed', message: '' });
    } catch (error) {
      this.note(connectionId, { state: 'failed', message: readFailure(error).message });
      throw error;
    }
  }

  /** Tries settings not saved yet; rejects with what to do when it fails. */
  async testSettings(draft: ConnectionDraft, password = ''): Promise<void> {
    await SSHService.TestSettings(connectionToSave(draft), password);
  }

  /**
   * Tests every saved connection at once; each test notes its own result.
   * Those whose password or passphrase the user types each time are left out.
   */
  async testAll(): Promise<void> {
    await Promise.all(
      this.connections()
        .filter(
          ({ authentication }) =>
            authentication !== Authentication.AuthenticationAsk &&
            authentication !== Authentication.AuthenticationKeyAsk,
        )
        .map((connection) => this.test(connection.id).catch(() => undefined)),
    );
  }

  private note(connectionId: string, check: ConnectionCheck): void {
    this.checks.update((checks) => ({ ...checks, [connectionId]: check }));
  }

  /** Opens an interactive session to the host in a new terminal. */
  async openSession(connectionId: string, terminalId: string): Promise<void> {
    await SSHService.OpenSession(connectionId, terminalId);
  }

  /** Where choosing a key file starts. */
  keysDirectory(): Promise<string> {
    return inDesktopHost() ? SSHService.KeysDirectory() : Promise.resolve('');
  }

  /** The ssh commands of the shell history, the latest first. */
  async shellHistoryCommands(): Promise<string[]> {
    return inDesktopHost() ? ((await SSHService.ShellHistoryCommands()) ?? []) : [];
  }

  /** Answers a request, with the password or the passphrase when it needs one. */
  async decide(requestId: string, decision: Decision, password = ''): Promise<void> {
    // The request leaves the list at once; the event confirms it.
    this.requests.update((requests) => requests.filter((request) => request.id !== requestId));
    await SSHService.Decide(requestId, decision, password);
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

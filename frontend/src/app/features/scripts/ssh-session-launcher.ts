import { Injectable, inject } from '@angular/core';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { ToastStore } from '@core/notifications/toast-store';
import { GlobalRunsStore } from './global-runs-store';

/** Opens an interactive SSH session in the scripts panel, where it can be run again. */
@Injectable({ providedIn: 'root' })
export class SSHSessionLauncher {
  private readonly connections = inject(SSHConnectionsStore);
  private readonly globalRuns = inject(GlobalRunsStore);
  private readonly toasts = inject(ToastStore);

  /** The terminal of the session, undefined when it could not open. */
  async open(connectionId: string, name: string): Promise<string | undefined> {
    const terminalId = crypto.randomUUID();
    try {
      await this.connections.openSession(connectionId, terminalId);
      await this.globalRuns.adopt(terminalId, name, () => this.open(connectionId, name));
      return terminalId;
    } catch (error) {
      this.toasts.showFailure(error);
      return undefined;
    }
  }
}

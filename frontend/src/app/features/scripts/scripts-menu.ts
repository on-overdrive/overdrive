import { Injectable, inject } from '@angular/core';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { ScriptsStore } from '@core/scripts/scripts-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { GlobalRunsStore } from './global-runs-store';
import { ScriptRunner } from './script-runner';
import { SSHSessionLauncher } from './ssh-session-launcher';

const SCRIPTS_GROUP = 'scripts';
const SSH_GROUP = 'ssh';

/**
 * The scripts menu of the title bar: every script, then a session to each SSH
 * connection, which a search field and filters narrow down.
 */
@Injectable({ providedIn: 'root' })
export class ScriptsMenu {
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly scripts = inject(ScriptsStore);
  private readonly runner = inject(ScriptRunner);
  private readonly panels = inject(PanelsStore);
  private readonly globalRuns = inject(GlobalRunsStore);
  private readonly ssh = inject(SSHConnectionsStore);
  private readonly sessions = inject(SSHSessionLauncher);

  open(event: MouseEvent): void {
    const scripts: MenuItem[] = this.scripts.byRecentRun().map((script) => ({
      label: script.name,
      icon: 'play',
      group: SCRIPTS_GROUP,
      hint:
        script.scope === 'global'
          ? 'global'
          : this.scripts.interpreter(script.interpreter)?.displayName,
      run: () => void this.runner.run(script),
    }));
    const connections: MenuItem[] = this.ssh.connections().map((connection) => ({
      label: connection.name,
      icon: 'terminal',
      group: SSH_GROUP,
      hint: connection.user ? `${connection.user}@${connection.host}` : connection.host,
      run: () => void this.sessions.open(connection.id, connection.name),
    }));
    this.contextMenu.openBelow(
      event,
      [
        ...(scripts.length > 0
          ? scripts
          : [{ label: 'No script yet', group: SCRIPTS_GROUP, disabled: true }]),
        {},
        ...(connections.length > 0
          ? connections
          : [{ label: 'No SSH connection yet', group: SSH_GROUP, disabled: true }]),
        {},
        ...(this.globalRuns.visibleRuns().length > 0
          ? [
              {
                label: 'Show the scripts panel',
                icon: 'terminal' as const,
                run: () => this.globalRuns.open.set(true),
              },
            ]
          : []),
        {
          label: 'Manage scripts…',
          icon: 'edit',
          group: SCRIPTS_GROUP,
          run: () => this.panels.openSettings('scripts'),
        },
        {
          label: 'Manage SSH connections…',
          icon: 'edit',
          group: SSH_GROUP,
          run: () => this.panels.openSettings('ssh'),
        },
      ],
      {
        searchPlaceholder: 'Search the scripts and connections',
        filters: [
          { group: SCRIPTS_GROUP, label: 'Scripts' },
          { group: SSH_GROUP, label: 'SSH' },
        ],
      },
    );
  }
}

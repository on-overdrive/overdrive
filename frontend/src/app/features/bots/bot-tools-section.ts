import { Component, computed, inject } from '@angular/core';
import {
  givesServer,
  leftOutTools,
  withName,
  withServer,
  withTool,
} from '@core/workspace/bot-server-choices';
import { AgentsStore } from '@core/workspace/agents-store';
import { McpServersStore } from '@core/workspace/mcp-servers-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { BotOverdriveTools, type OverdriveToolSwitch } from './bot-overdrive-tools';
import { BotServerRow, type ToolSwitch } from './bot-server-row';
import { BotSettingsDraft } from './bot-settings-draft';

/** The MCP servers of the library and the tools of Overdrive a bot gets. */
@Component({
  selector: 'app-bot-tools-section',
  imports: [TranslatePipe, Icon, BotServerRow, BotOverdriveTools],
  template: `
    @if (!takesServers()) {
      <p class="limit" role="note">
        <app-icon name="warning" [size]="14" />
        {{ '{agent} takes no MCP server of the library.' | t: { agent: agentName() } }}
      </p>
    } @else if (!canLeaveOut()) {
      <p class="limit" role="note">
        <app-icon name="warning" [size]="14" />
        {{
          '{agent} cannot leave a tool out: a bot on it gets all the tools of a server it is given.'
            | t: { agent: agentName() }
        }}
      </p>
    }
    <h3 class="card-title">{{ 'MCP servers' | t }}</h3>
    <div class="card">
      @for (server of servers.servers(); track server.id) {
        <app-bot-server-row
          [server]="server"
          [given]="given(server.id)"
          [leftOut]="leftOut(server.id)"
          [canLeaveOut]="canLeaveOut()"
          [available]="takesServers()"
          (givenChange)="give(server.id, $event)"
          (toolChange)="switchTool(server.id, $event)"
        />
      } @empty {
        <p class="empty">{{ 'No MCP server in the library yet' | t }}</p>
      }
      <button type="button" class="manage" (click)="manage()">
        <app-icon name="toolbox" [size]="14" />{{ 'Manage the servers in Skills & tools' | t }}
      </button>
    </div>
    <app-bot-overdrive-tools
      [leftOut]="draft.capabilities().leftOutOverdriveTools"
      [canLeaveOut]="canLeaveOut()"
      (toolChange)="switchOverdriveTool($event)"
    />
  `,
  styleUrl: './bot-settings-card.css',
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-7);
    }
    .limit {
      display: flex;
      gap: var(--space-4);
      margin: 0;
      padding: var(--space-4) var(--space-5);
      border: 1px solid color-mix(in srgb, var(--color-warning) 40%, transparent);
      border-radius: var(--radius-md);
      background: color-mix(in srgb, var(--color-warning) 10%, transparent);
      color: var(--color-text);
      font-size: var(--text-sm);
    }
    .limit app-icon {
      margin-top: 2px;
      color: var(--color-warning);
    }
    app-bot-server-row + app-bot-server-row {
      display: block;
      border-top: 1px solid var(--color-border);
    }
    .empty {
      margin: 0;
      padding: var(--space-5) var(--space-6);
      color: var(--color-text-subtle);
    }
    .manage {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      width: 100%;
      padding: var(--space-4) var(--space-6);
      border: none;
      border-top: 1px solid var(--color-border);
      border-radius: 0 0 var(--radius-lg) var(--radius-lg);
      background: none;
      color: var(--color-text-muted);
      text-align: start;
      cursor: pointer;
    }
    .manage:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
  `,
})
export class BotToolsSection {
  protected readonly draft = inject(BotSettingsDraft);
  protected readonly servers = inject(McpServersStore);
  private readonly agents = inject(AgentsStore);
  private readonly selection = inject(SelectionStore);

  protected readonly takesServers = computed(
    () =>
      this.agents.providers().find((agent) => agent.identifier === this.draft.agent())
        ?.supportsMcpServers ?? false,
  );
  protected readonly canLeaveOut = computed(
    () =>
      this.agents.providers().find((agent) => agent.identifier === this.draft.agent())
        ?.supportsMcpToolFilter ?? false,
  );
  protected readonly agentName = computed(() => this.agents.displayName(this.draft.agent()));

  protected given(serverId: string): boolean {
    return givesServer(this.draft.capabilities().servers, serverId);
  }

  protected leftOut(serverId: string): string[] {
    return leftOutTools(this.draft.capabilities().servers, serverId);
  }

  protected give(serverId: string, given: boolean): void {
    this.draft.change({ servers: withServer(this.draft.capabilities().servers, serverId, given) });
  }

  protected switchTool(serverId: string, change: ToolSwitch): void {
    this.draft.change({
      servers: withTool(this.draft.capabilities().servers, serverId, change.name, change.offered),
    });
  }

  protected switchOverdriveTool(change: OverdriveToolSwitch): void {
    this.draft.change({
      leftOutOverdriveTools: withName(
        this.draft.capabilities().leftOutOverdriveTools,
        change.name,
        !change.offered,
      ),
    });
  }

  protected manage(): void {
    this.selection.openSkills();
  }
}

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
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import {
  BotOverdriveTools,
  type OverdriveToolSwitch,
} from '../bot-overdrive-tools/bot-overdrive-tools';
import { BotServerRow, type ToolSwitch } from '../bot-server-row/bot-server-row';
import { BotSettingsDraft } from '../bot-settings-draft';

/** The MCP servers of the library and the tools of Overdrive a bot gets. */
@Component({
  selector: 'app-bot-tools-section',
  imports: [TranslatePipe, Icon, BotServerRow, BotOverdriveTools],
  templateUrl: './bot-tools-section.html',
  styleUrls: ['../bot-settings-card.css', './bot-tools-section.css'],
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

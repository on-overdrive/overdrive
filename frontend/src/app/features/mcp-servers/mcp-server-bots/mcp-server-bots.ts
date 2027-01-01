import { Component, inject, input } from '@angular/core';
import type { Bot } from '@backend/features/bots';
import { ToastStore } from '@core/notifications/toast-store';
import { capabilitiesOf, draftWith } from '@core/workspace/bot-capabilities';
import { givesServer, withServer } from '@core/workspace/bot-server-choices';
import { BotsStore } from '@core/workspace/bots-store';
import type { McpServer } from '@core/workspace/mcp-servers-store';
import { BotPortrait } from '@features/bots/bot-portrait';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The bots, each with a switch to give them an MCP server. */
@Component({
  selector: 'app-mcp-server-bots',
  imports: [TranslatePipe, BotPortrait],
  templateUrl: './mcp-server-bots.html',
  styleUrls: ['../mcp-card.css', './mcp-server-bots.css'],
})
export class McpServerBots {
  readonly server = input.required<McpServer>();

  protected readonly bots = inject(BotsStore);
  private readonly toasts = inject(ToastStore);

  protected gets(bot: Bot, serverId: string): boolean {
    return givesServer(capabilitiesOf(bot).servers, serverId);
  }

  protected async give(bot: Bot, given: boolean): Promise<void> {
    const capabilities = capabilitiesOf(bot);
    try {
      await this.bots.update(
        bot.id,
        draftWith(bot, {
          ...capabilities,
          servers: withServer(capabilities.servers, this.server().id, given),
        }),
      );
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

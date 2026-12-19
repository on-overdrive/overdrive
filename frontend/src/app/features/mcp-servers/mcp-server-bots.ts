import { Component, inject, input } from '@angular/core';
import type { Bot } from '@backend/features/bots';
import { ToastStore } from '@core/notifications/toast-store';
import { capabilitiesOf, draftWith } from '@core/workspace/bot-capabilities';
import { givesServer, withServer } from '@core/workspace/bot-server-choices';
import { BotsStore } from '@core/workspace/bots-store';
import type { McpServer } from '@core/workspace/mcp-servers-store';
import { BotAvatar } from '@shared/bot-avatar';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The bots, each with a switch to give them an MCP server. */
@Component({
  selector: 'app-mcp-server-bots',
  imports: [TranslatePipe, BotAvatar],
  template: `
    <h3 class="card-title">{{ 'Bots' | t }}</h3>
    <div class="card">
      @for (bot of bots.bots(); track bot.id) {
        <label class="row">
          <app-bot-avatar [avatar]="bot.avatar" [name]="bot.name" [size]="28" />
          <span class="row-text">
            <span class="row-label">{{ bot.name }}</span>
          </span>
          <input
            type="checkbox"
            class="switch"
            [attr.aria-label]="
              'Give {server} to {bot}' | t: { server: server().name, bot: bot.name }
            "
            [checked]="gets(bot, server().id)"
            [disabled]="!server().enabled"
            (change)="give(bot, $any($event.target).checked)"
          />
        </label>
      } @empty {
        <p class="empty">{{ 'No bot yet' | t }}</p>
      }
      @if (!server().enabled && bots.bots().length > 0) {
        <p class="note">{{ 'Turn the server on to give it to a bot' | t }}</p>
      }
    </div>
  `,
  styleUrl: './mcp-card.css',
  styles: `
    :host {
      display: block;
    }
    .row {
      flex-wrap: nowrap;
      gap: var(--space-5);
      cursor: pointer;
    }
    .row-text {
      flex: 1;
    }
    .empty,
    .note {
      margin: 0;
      padding: var(--space-5) var(--space-6);
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    .note {
      border-top: 1px solid var(--color-border);
    }
  `,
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

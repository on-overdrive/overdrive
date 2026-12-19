import { Component, inject, input } from '@angular/core';
import { ToastStore } from '@core/notifications/toast-store';
import { BotToolsStore } from '@core/workspace/bot-tools-store';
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
            [checked]="tools.gets(bot.id, server().id)"
            [disabled]="!server().enabled"
            (change)="give(bot.id, $any($event.target).checked)"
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
  protected readonly tools = inject(BotToolsStore);
  private readonly toasts = inject(ToastStore);

  protected async give(botId: string, given: boolean): Promise<void> {
    try {
      await this.tools.setServer(botId, this.server().id, given);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

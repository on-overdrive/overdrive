import { Component, computed, inject, input, output, signal } from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { McpServersStore, type McpServer } from '@core/workspace/mcp-servers-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { McpServerBots } from '../mcp-server-bots/mcp-server-bots';
import { McpServerForm } from '../mcp-server-form/mcp-server-form';
import { McpServerTools } from '../mcp-server-tools/mcp-server-tools';
import { joinCommandLine } from '../server-text';

/** One MCP server: whether it is on, how it connects, its tools and the bots that get it. */
@Component({
  selector: 'app-mcp-server-detail',
  imports: [TranslatePipe, Icon, McpServerForm, McpServerTools, McpServerBots],
  templateUrl: './mcp-server-detail.html',
  styleUrls: ['../mcp-card.css', './mcp-server-detail.css'],
})
export class McpServerDetail {
  readonly server = input.required<McpServer>();
  readonly removed = output<void>();

  private readonly store = inject(McpServersStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  protected readonly editing = signal(false);
  protected readonly connection = computed(() => {
    const server = this.server();
    return server.transport === 'http'
      ? server.url
      : joinCommandLine(server.command, server.arguments);
  });

  protected async enable(enabled: boolean): Promise<void> {
    try {
      await this.store.setEnabled(this.server().id, enabled);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async remove(): Promise<void> {
    const server = this.server();
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t('Remove {name}?', { name: server.name }),
      message: this.i18n.t('No bot gets this server any more. Its tools are not deleted anywhere.'),
      confirmLabel: 'Remove',
      tone: 'danger',
    });
    if (!confirmed) {
      return;
    }
    try {
      await this.store.remove(server.id);
      this.removed.emit();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

import { Component, computed, inject, signal } from '@angular/core';
import { ToastStore } from '@core/notifications/toast-store';
import { McpServersStore } from '@core/workspace/mcp-servers-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { EmptyState } from '@shared/empty-state/empty-state';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { McpServerDetail } from '../mcp-server-detail/mcp-server-detail';
import { McpServerForm } from '../mcp-server-form/mcp-server-form';
import { McpServerList, type NewServerKind } from '../mcp-server-list/mcp-server-list';

/**
 * Skills & tools: the MCP servers of the library on the left, the chosen one
 * on the right, with the bots that get it.
 */
@Component({
  selector: 'app-skills-view',
  imports: [TranslatePipe, EmptyState, IconButton, McpServerList, McpServerDetail, McpServerForm],
  host: { '(document:keydown.escape)': 'closeOnEscape($event)' },
  templateUrl: './skills-view.html',
  styleUrl: './skills-view.css',
})
export class SkillsView {
  protected readonly store = inject(McpServersStore);
  private readonly selection = inject(SelectionStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  protected readonly selectedId = signal('');
  /** How the server being added connects; none while none is added. */
  protected readonly creating = signal<NewServerKind | undefined>(undefined);
  /** The chosen server, else the first. */
  protected readonly selected = computed(() => {
    const servers = this.store.servers();
    return servers.find((server) => server.id === this.selectedId()) ?? servers[0];
  });

  protected pick(serverId: string): void {
    this.creating.set(undefined);
    this.selectedId.set(serverId);
  }

  protected added(serverId: string): void {
    this.creating.set(undefined);
    this.selectedId.set(serverId);
  }

  protected async importFromClaudeCode(): Promise<void> {
    try {
      const count = await this.store.importFromClaudeCode();
      this.toasts.show(
        count === 0
          ? this.i18n.t('No new server in Claude Code')
          : this.i18n.t(count === 1 ? '1 server imported' : '{count} servers imported', { count }),
        count === 0 ? 'information' : 'success',
      );
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected close(): void {
    this.selection.skillsOpen.set(false);
  }

  protected closeOnEscape(event: Event): void {
    if (!event.defaultPrevented) {
      this.close();
    }
  }
}

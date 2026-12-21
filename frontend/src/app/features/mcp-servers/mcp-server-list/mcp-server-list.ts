import { Component, inject, input, output } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import type { McpServer } from '@core/workspace/mcp-servers-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';

/** How a server is added. */
export type NewServerKind = 'stdio' | 'http';

/** The MCP servers of the library, with a plus to add one and a way to import them. */
@Component({
  selector: 'app-mcp-server-list',
  imports: [TranslatePipe, Icon, IconButton],
  templateUrl: './mcp-server-list.html',
  styleUrl: './mcp-server-list.css',
})
export class McpServerList {
  readonly servers = input.required<McpServer[]>();
  readonly selectedId = input('');
  readonly picked = output<string>();
  readonly adding = output<NewServerKind>();
  readonly imported = output<void>();

  private readonly contextMenu = inject(ContextMenuStore);
  private readonly i18n = inject(I18nStore);

  /** Tells whether the last test of a server passed, failed, or never ran. */
  protected stateOf(server: McpServer): 'ready' | 'failed' | 'unknown' {
    if (!server.enabled || !server.check) {
      return 'unknown';
    }
    return server.check.error ? 'failed' : 'ready';
  }

  protected openMenu(event: MouseEvent): void {
    this.contextMenu.openBelow(event, [
      {
        label: this.i18n.t('A local command'),
        icon: 'terminal',
        run: () => this.adding.emit('stdio'),
      },
      { label: this.i18n.t('An HTTP address'), icon: 'globe', run: () => this.adding.emit('http') },
      {},
      {
        label: this.i18n.t('Import from Claude Code'),
        icon: 'download',
        run: () => this.imported.emit(),
      },
    ]);
  }
}

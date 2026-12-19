import { Component, inject, input, output } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import type { McpServer } from '@core/workspace/mcp-servers-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';

/** How a server is added. */
export type NewServerKind = 'stdio' | 'http';

/** The MCP servers of the library, with a plus to add one and a way to import them. */
@Component({
  selector: 'app-mcp-server-list',
  imports: [TranslatePipe, Icon, IconButton],
  template: `
    <header>
      <h2>{{ 'MCP servers' | t }}</h2>
      <app-icon-button icon="plus" label="Add a server" (pressed)="openMenu($event)" />
    </header>
    <ul>
      @for (server of servers(); track server.id) {
        <li>
          <button
            type="button"
            [class.off]="!server.enabled"
            [attr.aria-current]="server.id === selectedId() ? 'true' : null"
            (click)="picked.emit(server.id)"
          >
            <span class="state" [attr.data-state]="stateOf(server)"></span>
            <span class="name">{{ server.name }}</span>
            <app-icon [name]="server.transport === 'http' ? 'globe' : 'terminal'" [size]="12" />
          </button>
        </li>
      }
    </ul>
    @if (servers().length === 0) {
      <p class="empty">{{ 'No MCP server yet' | t }}</p>
    }
    <button type="button" class="import" (click)="imported.emit()">
      <app-icon name="download" [size]="14" />{{ 'Import from Claude Code' | t }}
    </button>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
      min-height: 0;
      padding: var(--space-5);
      overflow-y: auto;
    }
    header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding-left: var(--space-4);
    }
    h2 {
      margin: 0;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
      font-weight: 500;
    }
    ul {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
      margin: 0;
      padding: 0;
      list-style: none;
    }
    li button,
    .import {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      width: 100%;
      min-height: 32px;
      padding: 0 var(--space-4);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text);
      text-align: left;
      cursor: pointer;
    }
    li button:hover,
    .import:hover {
      background: var(--color-hover);
    }
    li button[aria-current='true'] {
      background: var(--color-selection);
      color: var(--color-text-strong);
      font-weight: 500;
    }
    li button.off .name {
      color: var(--color-text-subtle);
    }
    .name {
      flex: 1;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    li app-icon {
      color: var(--color-text-subtle);
    }
    .state {
      flex: none;
      width: 7px;
      height: 7px;
      border-radius: 50%;
      background: var(--color-border-strong);
    }
    .state[data-state='ready'] {
      background: var(--color-success);
    }
    .state[data-state='failed'] {
      background: var(--color-danger);
    }
    .empty {
      margin: 0;
      padding: 0 var(--space-4);
      color: var(--color-text-subtle);
    }
    .import {
      margin-top: var(--space-3);
      color: var(--color-text-muted);
    }
  `,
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

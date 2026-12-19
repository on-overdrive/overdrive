import { Component, computed, inject, input, output, signal } from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { McpServersStore, type McpServer } from '@core/workspace/mcp-servers-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon';
import { McpServerBots } from './mcp-server-bots';
import { McpServerForm } from './mcp-server-form';
import { McpServerTools } from './mcp-server-tools';
import { joinCommandLine } from './server-text';

/** One MCP server: whether it is on, how it connects, its tools and the bots that get it. */
@Component({
  selector: 'app-mcp-server-detail',
  imports: [TranslatePipe, Icon, McpServerForm, McpServerTools, McpServerBots],
  template: `
    <header>
      <app-icon [name]="server().transport === 'http' ? 'globe' : 'terminal'" [size]="18" />
      <h2>{{ server().name }}</h2>
    </header>

    <div class="card">
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Enabled' | t }}</span>
          <span class="row-hint">{{ 'When off, no bot gets this server' | t }}</span>
        </span>
        <input
          type="checkbox"
          class="switch"
          [attr.aria-label]="'Enabled' | t"
          [checked]="server().enabled"
          (change)="enable($any($event.target).checked)"
        />
      </label>
    </div>

    <section>
      <h3 class="card-title">{{ 'Connection' | t }}</h3>
      <div class="card">
        @if (editing()) {
          <app-mcp-server-form
            [server]="server()"
            (saved)="editing.set(false)"
            (cancelled)="editing.set(false)"
          />
        } @else {
          <div class="row">
            <span class="row-text">
              <span class="row-label">{{
                (server().transport === 'http' ? 'HTTP address' : 'Local command') | t
              }}</span>
              <code class="row-hint">{{ connection() }}</code>
            </span>
            <span class="buttons">
              <button type="button" class="button small" (click)="editing.set(true)">
                <app-icon name="edit" [size]="12" />{{ 'Edit' | t }}
              </button>
              <button type="button" class="button small remove" (click)="remove()">
                {{ 'Remove' | t }}
              </button>
            </span>
          </div>
        }
      </div>
    </section>

    <app-mcp-server-tools [server]="server()" />
    <app-mcp-server-bots [server]="server()" />
  `,
  styleUrl: './mcp-card.css',
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-7);
    }
    header {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      color: var(--color-text-muted);
    }
    h2 {
      margin: 0;
      overflow: hidden;
      color: var(--color-text-strong);
      font-size: var(--text-xl);
      font-weight: 600;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    label.row {
      cursor: pointer;
    }
    code {
      font-family: var(--font-mono);
    }
    .buttons {
      display: flex;
      gap: var(--space-3);
    }
    .button app-icon {
      margin-right: var(--space-2);
    }
    .remove {
      color: var(--color-danger);
    }
  `,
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

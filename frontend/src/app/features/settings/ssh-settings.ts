import { Component, computed, inject, signal } from '@angular/core';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SSHConnectionEditor } from './ssh-connection-editor';
import { SSHGrantList } from './ssh-grant-list';

/** Marks the connection being created in the list. */
const NEW_CONNECTION = 'new';

/** The SSH connections agents may ask to use. */
@Component({
  selector: 'app-ssh-settings',
  imports: [TranslatePipe, Icon, SSHConnectionEditor, SSHGrantList],
  template: `
    <p class="intro">
      {{
        'Agents ask to run a command, copy files or forward a port on these hosts, and wait for your answer. Overdrive runs your own ssh, with your configuration and keys, which agents never see.'
          | t
      }}
    </p>
    <div class="layout">
      <nav [attr.aria-label]="'SSH connections' | t">
        @for (connection of store.connections(); track connection.id) {
          <button
            type="button"
            [attr.aria-current]="connection.id === selected()?.id ? 'true' : null"
            (click)="selectedId.set(connection.id)"
          >
            @if (store.checks()[connection.id]; as check) {
              <span
                class="dot"
                [attr.data-state]="check.state"
                [title]="
                  (check.state === 'passed'
                    ? 'Connected'
                    : check.state === 'checking'
                      ? 'Connecting…'
                      : check.message
                  ) | t
                "
              ></span>
            }
            <span class="label">{{ connection.name }}</span>
          </button>
        }
        <button
          type="button"
          class="new"
          [attr.aria-current]="creating() ? 'true' : null"
          (click)="selectedId.set(newConnection)"
        >
          <app-icon name="plus" [size]="12" /> {{ 'New connection' | t }}
        </button>
        @if (store.connections().length > 1) {
          <button type="button" class="new" [disabled]="testing()" (click)="testAll()">
            <app-icon name="passed" [size]="12" /> {{ 'Test all' | t }}
          </button>
        }
      </nav>
      <div class="detail">
        <app-ssh-connection-editor
          [connection]="selected()"
          (saved)="selectedId.set($event)"
          (deleted)="selectedId.set('')"
        />
        @if (selected(); as connection) {
          <app-ssh-grant-list [connectionId]="connection.id" />
        }
      </div>
    </div>
  `,
  styleUrls: ['./settings-section.css'],
  styles: `
    .intro {
      color: var(--color-text-muted);
    }
    .layout {
      display: grid;
      grid-template-columns: 150px minmax(0, 1fr);
      gap: var(--space-5);
    }
    nav {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
      min-width: 0;
    }
    nav button {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      overflow: hidden;
      padding: var(--space-3) var(--space-4);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text-muted);
      text-align: left;
      text-overflow: ellipsis;
      white-space: nowrap;
      cursor: pointer;
    }
    nav button:hover {
      background: var(--color-hover);
    }
    nav button[aria-current='true'] {
      background: var(--color-selection);
      color: var(--color-text-strong);
    }
    .label {
      overflow: hidden;
      text-overflow: ellipsis;
    }
    .dot {
      flex: none;
      width: 7px;
      height: 7px;
      border-radius: 50%;
      background: var(--color-text-muted);
    }
    .dot[data-state='passed'] {
      background: var(--color-success);
    }
    .dot[data-state='failed'] {
      background: var(--color-danger);
    }
    .dot[data-state='checking'] {
      animation: pulse 1s ease-in-out infinite;
    }
    @keyframes pulse {
      50% {
        opacity: 0.3;
      }
    }
    .new {
      display: inline-flex;
      align-items: center;
      gap: var(--space-3);
    }
    .detail {
      min-width: 0;
    }
  `,
})
export class SSHSettings {
  protected readonly store = inject(SSHConnectionsStore);
  protected readonly newConnection = NEW_CONNECTION;
  protected readonly selectedId = signal('');
  protected readonly creating = computed(
    () => this.selectedId() === NEW_CONNECTION || this.store.connections().length === 0,
  );
  /** The connection on screen: the chosen one, else the first; none while creating one. */
  protected readonly selected = computed(() => {
    if (this.creating()) {
      return undefined;
    }
    const connections = this.store.connections();
    return connections.find((connection) => connection.id === this.selectedId()) ?? connections[0];
  });

  protected readonly testing = signal(false);

  protected async testAll(): Promise<void> {
    this.testing.set(true);
    await this.store.testAll();
    this.testing.set(false);
  }

  constructor() {
    // Grants change as agents are allowed: the list is read again on opening.
    void this.store.refreshGrants();
  }
}

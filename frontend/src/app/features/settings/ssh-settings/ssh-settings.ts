import { Component, computed, inject, signal } from '@angular/core';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SSHConnectionEditor } from '../ssh-connection-editor/ssh-connection-editor';
import { SSHGrantList } from '../ssh-grant-list/ssh-grant-list';

/** Marks the connection being created in the list. */
const NEW_CONNECTION = 'new';

/** The SSH connections agents may ask to use. */
@Component({
  selector: 'app-ssh-settings',
  imports: [TranslatePipe, Icon, SSHConnectionEditor, SSHGrantList],
  templateUrl: './ssh-settings.html',
  styleUrls: ['../settings-section.css', './ssh-settings.css'],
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

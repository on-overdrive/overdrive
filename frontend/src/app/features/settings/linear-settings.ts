import { Component, computed, inject } from '@angular/core';
import { ConnectionsStore } from '@core/integrations/connections-store';
import { LinearStore } from '@core/integrations/linear-store';
import { ConnectionCard } from './connection-card/connection-card';
import type { ConnectionFields, ConnectionState, Connector } from './connection';

const API_KEYS_PAGE = 'https://linear.app/settings/account/security';

/** What Linear is, and what its connection asks for. */
export const LINEAR_FIELDS: ConnectionFields = {
  icon: 'kanban',
  title: 'Linear',
  summary: 'Start a task from an issue identifier or link',
  siteOptional: true,
  tokenPage: () => API_KEYS_PAGE,
};

/** Connects a Linear workspace with a personal API key. */
@Component({
  selector: 'app-linear-settings',
  imports: [ConnectionCard],
  template: `<app-connection-card [fields]="fields" [state]="state()" [connector]="connector" />`,
})
export class LinearSettings {
  private readonly linear = inject(LinearStore);
  private readonly connections = inject(ConnectionsStore);
  protected readonly fields = LINEAR_FIELDS;
  protected readonly connector: Connector = {
    save: (request) => this.linear.save(request.token),
    test: () => this.connections.test('linear'),
    disconnect: () => this.linear.disconnect(),
  };

  protected readonly state = computed<ConnectionState>(() => {
    const configuration = this.linear.configuration();
    return {
      siteUrl: '',
      user: '',
      hasToken: configuration.hasKey,
      saved: configuration.hasKey,
    };
  });
}

import { Component, computed, inject } from '@angular/core';
import { LinearStore } from '@core/integrations/linear-store';
import {
  ConnectionCard,
  type ConnectionFields,
  type ConnectionState,
  type Connector,
} from './connection-card';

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
  protected readonly fields = LINEAR_FIELDS;
  protected readonly connector: Connector = {
    save: (request) => this.linear.save(request.token),
    test: async () => {
      const account = await this.linear.testConnection();
      return account.organization
        ? `${account.displayName} (${account.organization})`
        : account.displayName;
    },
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

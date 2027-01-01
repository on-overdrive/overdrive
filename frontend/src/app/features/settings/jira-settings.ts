import { Component, computed, inject } from '@angular/core';
import { ConnectionsStore } from '@core/integrations/connections-store';
import { JiraStore } from '@core/integrations/jira-store';
import { ConnectionCard } from './connection-card/connection-card';
import type { ConnectionFields, ConnectionState, Connector } from './connection';

const API_TOKENS_PAGE = 'https://id.atlassian.com/manage-profile/security/api-tokens';

/** What Jira is, and what its connection asks for. */
export const JIRA_FIELDS: ConnectionFields = {
  icon: 'kanban',
  title: 'Jira',
  summary: 'Start a task from an issue key or link',
  siteLabel: 'Site',
  sitePlaceholder: 'https://acme.atlassian.net',
  siteOptional: false,
  userLabel: 'Email',
  userPlaceholder: 'Empty for a Jira Server token',
  userOptional: true,
  tokenPage: (siteUrl) =>
    siteUrl && !siteUrl.includes('atlassian.net')
      ? `${siteUrl}/secure/ViewProfile.jspa`
      : API_TOKENS_PAGE,
};

/** Connects a Jira site, so a task can start from an issue. */
@Component({
  selector: 'app-jira-settings',
  imports: [ConnectionCard],
  template: `<app-connection-card [fields]="fields" [state]="state()" [connector]="connector" />`,
})
export class JiraSettings {
  private readonly jira = inject(JiraStore);
  private readonly connections = inject(ConnectionsStore);
  protected readonly fields = JIRA_FIELDS;
  protected readonly connector: Connector = {
    save: (request) =>
      this.jira.save({ siteUrl: request.siteUrl, email: request.user, token: request.token }),
    test: () => this.connections.test('jira'),
    disconnect: () => this.jira.disconnect(),
  };

  protected readonly state = computed<ConnectionState>(() => {
    const configuration = this.jira.configuration();
    return {
      siteUrl: configuration.siteUrl,
      user: configuration.email,
      hasToken: configuration.hasToken,
      saved: configuration.siteUrl !== '' || configuration.hasToken,
    };
  });
}

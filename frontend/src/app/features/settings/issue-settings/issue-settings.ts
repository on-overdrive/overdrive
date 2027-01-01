import { Component, signal } from '@angular/core';
import type { IssueTracker } from '@core/integrations/issue-trackers-store';
import { JIRA_FIELDS, JiraSettings } from '../jira-settings';
import { LINEAR_FIELDS, LinearSettings } from '../linear-settings';
import { ServiceTabs, type ServiceTab } from '../service-tabs/service-tabs';

/** The trackers holding the issues, one tab each. */
@Component({
  selector: 'app-issue-settings',
  imports: [ServiceTabs, JiraSettings, LinearSettings],
  template: `
    <app-service-tabs [services]="services" [(chosen)]="chosen" />
    @switch (chosen()) {
      @case ('jira') {
        <app-jira-settings />
      }
      @case ('linear') {
        <app-linear-settings />
      }
    }
  `,
  styleUrl: '../service-page.css',
})
export class IssueSettings {
  protected readonly services: ServiceTab<IssueTracker>[] = [
    { identifier: 'jira', ...JIRA_FIELDS },
    { identifier: 'linear', ...LINEAR_FIELDS },
  ];
  protected readonly chosen = signal<IssueTracker | undefined>(undefined);
}

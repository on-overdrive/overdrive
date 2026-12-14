import { Component, computed, inject, model } from '@angular/core';
import type { IssueTracker } from '@core/integrations/issue-trackers-store';
import { ConnectionsStore } from '@core/integrations/connections-store';
import { JIRA_FIELDS, JiraSettings } from '@features/settings/jira-settings';
import { LINEAR_FIELDS, LinearSettings } from '@features/settings/linear-settings';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ServicePicker, type ServiceChoice } from './service-picker';

const TRACKERS = [
  { identifier: 'jira', fields: JIRA_FIELDS },
  { identifier: 'linear', fields: LINEAR_FIELDS },
] as const;

/** The step of the issues: pick the tracker, then connect it. */
@Component({
  selector: 'app-onboarding-issue-tracker',
  imports: [TranslatePipe, ServicePicker, JiraSettings, LinearSettings],
  template: `
    <p class="lead">
      {{
        'Connect Jira or Linear to start tasks from your issues and bring their details to the agent. You can do it later in the settings.'
          | t
      }}
    </p>
    <app-service-picker [services]="services()" [(chosen)]="chosen" />
    @switch (chosen()) {
      @case ('jira') {
        <app-jira-settings />
      }
      @case ('linear') {
        <app-linear-settings />
      }
    }
  `,
  styleUrl: './onboarding-service-step.css',
})
export class OnboardingIssueTracker {
  readonly chosen = model<IssueTracker | undefined>();
  private readonly connections = inject(ConnectionsStore);

  protected readonly services = computed<ServiceChoice<IssueTracker>[]>(() =>
    TRACKERS.map(({ identifier, fields: { icon, title, summary } }) => ({
      identifier,
      icon,
      title,
      summary,
      connected: this.connections.connected().has(identifier),
    })),
  );
}

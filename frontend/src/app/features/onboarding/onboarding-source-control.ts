import { Component, computed, inject, model } from '@angular/core';
import { ConnectionsStore } from '@core/integrations/connections-store';
import type { GitServer } from '@core/integrations/reviews-store';
import { GIT_SERVER_FIELDS, GitServerSettings } from '@features/settings/git-server-settings';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ServicePicker, type ServiceChoice } from './service-picker';

const GIT_SERVERS: GitServer[] = ['github', 'gitlab', 'gitea'];

/** The step of the source control: pick the server, then connect it. */
@Component({
  selector: 'app-onboarding-source-control',
  imports: [TranslatePipe, ServicePicker, GitServerSettings],
  template: `
    <p class="lead">
      {{
        'Connect GitHub, GitLab or Gitea to follow your pull requests, review them with an agent and babysit them. You can do it later in the settings.'
          | t
      }}
    </p>
    <app-service-picker [services]="services()" [(chosen)]="chosen" />
    @if (chosen(); as server) {
      <app-git-server-settings [only]="server" />
    }
  `,
  styleUrl: './onboarding-service-step.css',
})
export class OnboardingSourceControl {
  readonly chosen = model<GitServer | undefined>();
  private readonly connections = inject(ConnectionsStore);

  protected readonly services = computed<ServiceChoice<GitServer>[]>(() => {
    const connected = this.connections.connected();
    return GIT_SERVERS.map((identifier) => {
      const { icon, title, summary } = GIT_SERVER_FIELDS[identifier];
      return { identifier, icon, title, summary, connected: connected.has(identifier) };
    });
  });

  constructor() {
    // Finds the logins of the command line tools, which work without a token.
    void this.connections.testAll();
  }
}

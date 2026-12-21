import { Component, signal } from '@angular/core';
import { JENKINS_FIELDS, JenkinsSettings } from '../jenkins-settings/jenkins-settings';
import { ServiceTabs, type ServiceTab } from '../service-tabs/service-tabs';
import { SONAR_FIELDS, SonarSettings } from '../sonar-settings/sonar-settings';

type Service = 'jenkins' | 'sonar';

/** The services building and checking the branches, one tab each. */
@Component({
  selector: 'app-continuous-integration-settings',
  imports: [ServiceTabs, JenkinsSettings, SonarSettings],
  template: `
    <app-service-tabs [services]="services" [(chosen)]="chosen" />
    @switch (chosen()) {
      @case ('jenkins') {
        <app-jenkins-settings />
      }
      @case ('sonar') {
        <app-sonar-settings />
      }
    }
  `,
  styleUrl: '../service-page.css',
})
export class ContinuousIntegrationSettings {
  protected readonly services: ServiceTab<Service>[] = [
    { identifier: 'jenkins', ...JENKINS_FIELDS },
    { identifier: 'sonar', ...SONAR_FIELDS },
  ];
  protected readonly chosen = signal<Service | undefined>(undefined);
}

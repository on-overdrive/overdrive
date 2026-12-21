import { Component, computed, inject } from '@angular/core';
import { ConnectionsStore } from '@core/integrations/connections-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ConnectionCard } from '../connection-card/connection-card';
import type { ConnectionFields, ConnectionState, Connector } from '../connection';

const SONAR_CLOUD_SITE = 'https://sonarcloud.io';

/** What Sonar is, and what its connection asks for. */
export const SONAR_FIELDS: ConnectionFields = {
  icon: 'gauge',
  title: 'Sonar',
  summary: 'Quality gate and issues of each branch',
  siteLabel: 'SonarQube Server',
  sitePlaceholder: 'Optional, such as https://sonar.acme.com',
  siteOptional: true,
  tokenPage: (siteUrl) => `${siteUrl || SONAR_CLOUD_SITE}/account/security`,
};

/**
 * Connects SonarQube Cloud or a SonarQube Server, and tells the Sonar project
 * of each project: the one its build files name, or one chosen by hand.
 */
@Component({
  selector: 'app-sonar-settings',
  imports: [TranslatePipe, ConnectionCard, ProjectAvatar],
  templateUrl: './sonar-settings.html',
  styleUrls: ['../settings-section.css', '../settings-card.css', './sonar-settings.css'],
})
export class SonarSettings {
  private readonly reviews = inject(ReviewsStore);
  private readonly connections = inject(ConnectionsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly projects = inject(ProjectsStore);
  protected readonly fields = SONAR_FIELDS;
  private readonly sonar = computed(() => this.reviews.configuration().sonar);
  protected readonly chosen = computed(() => this.sonar().projects ?? {});
  protected readonly detected = computed(() => this.sonar().detected ?? {});
  protected readonly connector: Connector = {
    save: (request) => this.reviews.save({ service: 'sonar', ...request }),
    test: () => this.connections.test('sonar'),
    disconnect: () => this.reviews.disconnect('sonar'),
  };

  protected readonly state = computed<ConnectionState>(() => {
    const sonar = this.sonar();
    return {
      siteUrl: sonar.siteUrl,
      user: '',
      hasToken: sonar.hasToken,
      saved: sonar.siteUrl !== '' || sonar.hasToken,
    };
  });

  protected projectHint(projectId: string): string {
    if (this.chosen()[projectId]) {
      return 'Chosen project';
    }
    return this.detected()[projectId] ? 'Found in the build files' : 'No Sonar project found';
  }

  protected async saveProject(projectId: string, projectKey: string): Promise<void> {
    try {
      await this.reviews.setSonarProject(projectId, projectKey);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

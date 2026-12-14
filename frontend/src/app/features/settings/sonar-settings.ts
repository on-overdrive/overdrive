import { Component, computed, inject } from '@angular/core';
import { ConnectionsStore } from '@core/integrations/connections-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { ProjectAvatar } from '@shared/project-avatar';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import {
  ConnectionCard,
  type ConnectionFields,
  type ConnectionState,
  type Connector,
} from './connection-card';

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
  template: `
    <app-connection-card [fields]="fields" [state]="state()" [connector]="connector" />
    @if (state().saved && projects.visible().length > 0) {
      <section>
        <h3 class="card-title">{{ 'Sonar projects' | t }}</h3>
        <div class="card">
          @for (project of projects.visible(); track project.id) {
            <div class="row">
              <span class="project">
                <app-project-avatar
                  [name]="project.name"
                  [color]="project.avatarColor"
                  [letter]="project.avatarLetter"
                  [size]="20"
                />
                <span class="row-text">
                  <span class="row-label">{{ project.name }}</span>
                  <span class="row-hint">{{ projectHint(project.id) | t }}</span>
                </span>
              </span>
              <input
                class="text-input monospace"
                spellcheck="false"
                [placeholder]="detected()[project.id] ?? 'acme_api'"
                [attr.aria-label]="'Sonar project key of {project}' | t: { project: project.name }"
                [value]="chosen()[project.id] ?? ''"
                (keydown.enter)="$any($event.target).blur()"
                (change)="saveProject(project.id, $any($event.target).value)"
              />
            </div>
          }
        </div>
        <p class="hint">
          {{
            'Leave a key empty to use the one sonar-project.properties, build.gradle, pom.xml or package.json names.'
              | t
          }}
        </p>
      </section>
    }
  `,
  styleUrls: ['./settings-section.css', './settings-card.css'],
  styles: `
    .project {
      display: flex;
      flex: 1;
      align-items: center;
      gap: var(--space-4);
      min-width: 0;
    }
    .row-label {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .text-input {
      flex: 0 1 280px;
      min-width: 0;
    }
    .hint {
      margin: var(--space-3) 0 0 var(--space-2);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
  `,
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

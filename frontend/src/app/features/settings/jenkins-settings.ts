import { Component, computed, inject } from '@angular/core';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { ProjectAvatar } from '@shared/project-avatar';
import {
  ConnectionCard,
  type ConnectionFields,
  type ConnectionState,
  type Connector,
} from './connection-card';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { jenkinsTokenPage } from './jenkins-token-page';

const JENKINS_FIELDS: ConnectionFields = {
  icon: 'build',
  title: 'Jenkins',
  summary: 'Builds of each branch',
  siteLabel: 'Server',
  sitePlaceholder: 'https://jenkins.acme.com',
  siteOptional: false,
  userLabel: 'User',
  tokenPage: jenkinsTokenPage,
};

/** Connects Jenkins and names the job that builds each project. */
@Component({
  selector: 'app-jenkins-settings',
  imports: [TranslatePipe, ConnectionCard, ProjectAvatar],
  template: `
    <app-connection-card [fields]="fields" [state]="state()" [connector]="connector" />
    @if (projects.visible().length > 0) {
      <section>
        <h3 class="card-title">{{ 'Jobs' | t }}</h3>
        <div class="card">
          @for (project of projects.visible(); track project.id) {
            <label class="row">
              <span class="project">
                <app-project-avatar
                  [name]="project.name"
                  [color]="project.avatarColor"
                  [letter]="project.avatarLetter"
                  [size]="20"
                />
                <span class="row-label">{{ project.name }}</span>
              </span>
              <input
                class="text-input monospace"
                spellcheck="false"
                placeholder="team/api"
                [attr.aria-label]="'Jenkins job of {project}' | t: { project: project.name }"
                [value]="jobs()[project.id] ?? ''"
                (keydown.enter)="$any($event.target).blur()"
                (change)="saveJob(project.id, $any($event.target).value)"
              />
            </label>
          }
        </div>
      </section>
    }
  `,
  styleUrls: ['./settings-section.css', './settings-card.css'],
  styles: `
    .project {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      min-width: 0;
    }
    .row-label {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .row input {
      max-width: 280px;
    }
  `,
})
export class JenkinsSettings {
  private readonly reviews = inject(ReviewsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly projects = inject(ProjectsStore);
  protected readonly fields = JENKINS_FIELDS;
  protected readonly jobs = computed(() => this.reviews.configuration().jenkins.jobs ?? {});
  protected readonly connector: Connector = {
    save: (request) => this.reviews.save({ service: 'jenkins', ...request }),
    test: () => this.reviews.testConnection('jenkins'),
    disconnect: () => this.reviews.disconnect('jenkins'),
  };

  protected readonly state = computed<ConnectionState>(() => {
    const jenkins = this.reviews.configuration().jenkins;
    return {
      siteUrl: jenkins.siteUrl,
      user: jenkins.user,
      hasToken: jenkins.hasToken,
      saved: jenkins.siteUrl !== '' || jenkins.hasToken,
    };
  });

  protected async saveJob(projectId: string, job: string): Promise<void> {
    try {
      await this.reviews.setJenkinsJob(projectId, job);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

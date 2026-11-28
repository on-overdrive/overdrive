import { Component, computed, inject } from '@angular/core';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { ProjectAvatar } from '@shared/project-avatar';
import { ConnectionForm, type ConnectionFields } from './connection-form';

const JENKINS_FIELDS: ConnectionFields = {
  service: 'jenkins',
  siteLabel: 'Server',
  sitePlaceholder: 'https://jenkins.acme.com',
  siteOptional: false,
  withUser: true,
  tokenHint: 'An API token of the user.',
  tokenPage: (siteUrl) => (siteUrl ? `${siteUrl}/me/configure` : ''),
};

/** Connects Jenkins and names the job that builds each project. */
@Component({
  selector: 'app-jenkins-settings',
  imports: [ConnectionForm, ProjectAvatar],
  template: `
    <p class="muted">
      Shows the last build of each branch, and starts it again from the Commit tab.
    </p>
    <app-connection-form
      [fields]="fields"
      [savedSiteUrl]="jenkins().siteUrl"
      [savedUser]="jenkins().user"
      [hasToken]="jenkins().hasToken"
      [connected]="jenkins().siteUrl !== '' || jenkins().hasToken"
    />
    <div class="jobs">
      <span class="field-label">Jobs</span>
      <span class="field-hint">
        The path of the job building each project, such as team/api. For a multibranch pipeline,
        Overdrive reads the job of each branch inside it.
      </span>
      @for (project of projects.visible(); track project.id) {
        <label class="job">
          <app-project-avatar
            [name]="project.name"
            [color]="project.avatarColor"
            [letter]="project.avatarLetter"
            [size]="20"
          />
          <span class="name">{{ project.name }}</span>
          <input
            class="text-input monospace"
            spellcheck="false"
            placeholder="No job"
            [attr.aria-label]="'Jenkins job of ' + project.name"
            [value]="jobs()[project.id] ?? ''"
            (keydown.enter)="$any($event.target).blur()"
            (change)="saveJob(project.id, $any($event.target).value)"
          />
        </label>
      }
    </div>
  `,
  styleUrl: './settings-section.css',
  styles: `
    :host {
      gap: var(--space-4);
    }
    .jobs {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
      max-width: 560px;
      margin-top: var(--space-5);
    }
    .job {
      display: grid;
      grid-template-columns: auto minmax(0, 160px) minmax(0, 1fr);
      align-items: center;
      gap: var(--space-4);
    }
    .name {
      overflow: hidden;
      color: var(--color-text-strong);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  `,
})
export class JenkinsSettings {
  private readonly reviews = inject(ReviewsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly projects = inject(ProjectsStore);
  protected readonly jenkins = computed(() => this.reviews.configuration().jenkins);
  protected readonly jobs = computed(() => this.jenkins().jobs ?? {});
  protected readonly fields = JENKINS_FIELDS;

  protected async saveJob(projectId: string, job: string): Promise<void> {
    try {
      await this.reviews.setJenkinsJob(projectId, job);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

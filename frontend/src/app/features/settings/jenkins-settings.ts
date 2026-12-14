import { Component, computed, effect, inject, signal } from '@angular/core';
import { ConnectionsStore } from '@core/integrations/connections-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { Icon } from '@shared/icon';
import { ProjectAvatar } from '@shared/project-avatar';
import {
  ConnectionCard,
  type ConnectionFields,
  type ConnectionState,
  type Connector,
} from './connection-card';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { jenkinsTokenPage } from './jenkins-token-page';

/** What Jenkins is, and what its connection asks for. */
export const JENKINS_FIELDS: ConnectionFields = {
  icon: 'build',
  title: 'Jenkins',
  summary: 'Builds of each branch',
  siteLabel: 'Server',
  sitePlaceholder: 'https://jenkins.acme.com',
  siteOptional: false,
  userLabel: 'User',
  tokenPage: jenkinsTokenPage,
};

/**
 * Connects Jenkins and tells the job that builds each project: the one found
 * on the server, or one chosen by hand. Jenkins can be turned off per project.
 */
@Component({
  selector: 'app-jenkins-settings',
  imports: [TranslatePipe, ConnectionCard, Icon, ProjectAvatar],
  template: `
    @if (detectedServer(); as server) {
      <div class="detected-server" role="status">
        <app-icon name="sparkle" [size]="14" />
        <span class="detected-text">
          {{ 'Found {server} in your environment.' | t: { server: server } }}
        </span>
        <button type="button" class="button small" [disabled]="busy()" (click)="useDetected()">
          {{ 'Use it' | t }}
        </button>
      </div>
    }
    <app-connection-card [fields]="fields" [state]="state()" [connector]="connector" />
    @if (state().saved && projects.visible().length > 0) {
      <section>
        <h3 class="card-title">{{ 'Jobs' | t }}</h3>
        <div class="card">
          @for (project of projects.visible(); track project.id) {
            <div class="row" [class.off]="disabled()[project.id]">
              <span class="project">
                <app-project-avatar
                  [name]="project.name"
                  [color]="project.avatarColor"
                  [letter]="project.avatarLetter"
                  [size]="20"
                />
                <span class="row-text">
                  <span class="row-label">{{ project.name }}</span>
                  <span class="row-hint">{{ jobHint(project.id) | t }}</span>
                </span>
              </span>
              <span class="controls">
                <input
                  class="text-input monospace"
                  spellcheck="false"
                  [placeholder]="detectedJobs()[project.id] ?? 'team/api'"
                  [attr.aria-label]="'Jenkins job of {project}' | t: { project: project.name }"
                  [disabled]="disabled()[project.id]"
                  [value]="jobs()[project.id] ?? ''"
                  (keydown.enter)="$any($event.target).blur()"
                  (change)="saveJob(project.id, $any($event.target).value)"
                />
                <input
                  type="checkbox"
                  class="switch"
                  [attr.aria-label]="'Read the builds of {project}' | t: { project: project.name }"
                  [checked]="!disabled()[project.id]"
                  (change)="setEnabled(project.id, $any($event.target).checked)"
                />
              </span>
            </div>
          }
        </div>
        <p class="hint">
          {{
            'Leave a job empty to use the one found on the server, named like the repository.' | t
          }}
        </p>
      </section>
    }
  `,
  styleUrls: ['./settings-section.css', './settings-card.css'],
  styles: `
    .detected-server {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      padding: var(--space-4) var(--space-5);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-surface);
      color: var(--color-text-strong);
      font-size: var(--text-sm);
    }
    .detected-text {
      flex: 1;
      min-width: 0;
      overflow-wrap: anywhere;
    }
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
    .controls {
      display: flex;
      flex: 0 1 320px;
      align-items: center;
      gap: var(--space-5);
      min-width: 0;
    }
    .controls .text-input {
      flex: 1;
      min-width: 0;
    }
    .row.off .project {
      opacity: 0.55;
    }
    .hint {
      margin: var(--space-3) 0 0 var(--space-2);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
  `,
})
export class JenkinsSettings {
  private readonly reviews = inject(ReviewsStore);
  private readonly connections = inject(ConnectionsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly projects = inject(ProjectsStore);
  protected readonly fields = JENKINS_FIELDS;
  private readonly jenkins = computed(() => this.reviews.configuration().jenkins);
  protected readonly jobs = computed(() => this.jenkins().jobs ?? {});
  protected readonly disabled = computed(() => this.jenkins().disabled ?? {});
  /** The job found on the server for each project without a chosen one. */
  protected readonly detectedJobs = signal<Record<string, string>>({});
  protected readonly busy = signal(false);
  protected readonly connector: Connector = {
    save: (request) => this.reviews.save({ service: 'jenkins', ...request }),
    test: () => this.connections.test('jenkins'),
    disconnect: () => this.reviews.disconnect('jenkins'),
  };

  protected readonly state = computed<ConnectionState>(() => {
    const jenkins = this.jenkins();
    return {
      siteUrl: jenkins.siteUrl,
      user: jenkins.user,
      hasToken: jenkins.hasToken,
      saved: jenkins.siteUrl !== '' || jenkins.hasToken,
    };
  });

  /** The server the environment names, offered while none is saved. */
  protected readonly detectedServer = computed(() => {
    const jenkins = this.jenkins();
    return jenkins.siteUrl === '' && !jenkins.hasToken ? jenkins.detected?.siteUrl || '' : '';
  });

  constructor() {
    // The jobs are looked for again once connected, and after each change.
    effect(() => {
      const jenkins = this.jenkins();
      if (jenkins.siteUrl !== '' && jenkins.hasToken) {
        void this.detectJobs();
      } else {
        this.detectedJobs.set({});
      }
    });
  }

  protected jobHint(projectId: string): string {
    if (this.disabled()[projectId]) {
      return 'Builds are not read';
    }
    if (this.jobs()[projectId]) {
      return 'Chosen job';
    }
    return this.detectedJobs()[projectId] ? 'Found on the server' : 'No job found';
  }

  protected async saveJob(projectId: string, job: string): Promise<void> {
    try {
      await this.reviews.setJenkinsJob(projectId, job);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async setEnabled(projectId: string, enabled: boolean): Promise<void> {
    try {
      await this.reviews.setJenkinsEnabled(projectId, enabled);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async useDetected(): Promise<void> {
    this.busy.set(true);
    try {
      await this.reviews.useDetectedJenkins();
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.busy.set(false);
    }
  }

  private async detectJobs(): Promise<void> {
    try {
      this.detectedJobs.set(await this.reviews.detectJenkinsJobs());
    } catch {
      this.detectedJobs.set({});
    }
  }
}

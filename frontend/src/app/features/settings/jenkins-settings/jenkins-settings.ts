import { Component, computed, effect, inject, signal } from '@angular/core';
import { ConnectionsStore } from '@core/integrations/connections-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { Icon } from '@shared/icon/icon';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import { ConnectionCard } from '../connection-card/connection-card';
import type { ConnectionFields, ConnectionState, Connector } from '../connection';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { jenkinsTokenPage } from '../jenkins-token-page';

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
  templateUrl: './jenkins-settings.html',
  styleUrls: ['../settings-section.css', '../settings-card.css', './jenkins-settings.css'],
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

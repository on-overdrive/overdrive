import { Component, computed, inject, input, signal } from '@angular/core';
import { ConnectionsStore } from '@core/integrations/connections-store';
import { ReviewsStore, type ReviewService } from '@core/integrations/reviews-store';
import { PullRequestBoardStore } from '@features/pull-request-board/pull-request-board-store';
import { AutomergeCard } from './automerge-card';
import { BabysitterCard } from './babysitter-card';
import { PullRequestBoardCard } from './pull-request-board-card';
import { ReviewPromptCard } from './review-prompt-card';
import { ServiceTabs, type ServiceTab } from './service-tabs';
import {
  ConnectionCard,
  type ConnectionFields,
  type ConnectionState,
  type Connector,
} from './connection-card';

const GITHUB_FIELDS: ConnectionFields = {
  icon: 'github',
  title: 'GitHub',
  summary: 'Pull requests and checks',
  siteLabel: 'Enterprise server',
  sitePlaceholder: 'Optional, such as https://github.acme.com',
  siteOptional: true,
  tokenPage: (siteUrl) =>
    `${siteUrl || 'https://github.com'}/settings/tokens/new?scopes=repo&description=Overdrive`,
};

const GITLAB_FIELDS: ConnectionFields = {
  icon: 'gitlab',
  title: 'GitLab',
  summary: 'Merge requests and pipelines',
  siteLabel: 'Self-managed site',
  sitePlaceholder: 'Optional, such as https://gitlab.acme.com',
  siteOptional: true,
  tokenPage: (siteUrl) =>
    `${siteUrl || 'https://gitlab.com'}/-/user_settings/personal_access_tokens?name=Overdrive&scopes=api`,
};

const GITEA_FIELDS: ConnectionFields = {
  icon: 'fork',
  title: 'Gitea',
  summary: 'Pull requests, on Gitea or Forgejo',
  siteLabel: 'Site',
  sitePlaceholder: 'https://gitea.acme.com',
  siteOptional: false,
  tokenPage: (siteUrl) => (siteUrl ? `${siteUrl}/user/settings/applications` : ''),
  // The account, the search and the comments of pull requests, which Gitea
  // counts as issues, then the pull requests themselves, created and merged.
  tokenPermissions: [
    { name: 'user', access: 'Read' },
    { name: 'issue', access: 'Read' },
    { name: 'repository', access: 'Read and write' },
  ],
  tokenAdvice: 'To reach private repositories, choose “All” rather than “Public only”.',
};

/** A server hosting repositories. */
export type GitServer = Extract<ReviewService, 'github' | 'gitlab' | 'gitea'>;

/** What each server is, and what its connection asks for. */
export const GIT_SERVER_FIELDS: Record<GitServer, ConnectionFields> = {
  github: GITHUB_FIELDS,
  gitlab: GITLAB_FIELDS,
  gitea: GITEA_FIELDS,
};

/** Connects the servers hosting the repositories, one tab each: GitHub, GitLab and Gitea. */
@Component({
  selector: 'app-git-server-settings',
  imports: [
    ServiceTabs,
    ConnectionCard,
    PullRequestBoardCard,
    ReviewPromptCard,
    BabysitterCard,
    AutomergeCard,
  ],
  template: `
    @if (!only()) {
      <app-service-tabs [services]="servers" [(chosen)]="chosen" />
    }
    @if (shows('github')) {
      <app-connection-card
        [fields]="fields.github"
        [state]="github()"
        [connector]="githubConnector"
      />
    }
    @if (shows('gitlab')) {
      <app-connection-card
        [fields]="fields.gitlab"
        [state]="gitlab()"
        [connector]="gitlabConnector"
      />
    }
    @if (shows('gitea')) {
      <app-connection-card [fields]="fields.gitea" [state]="gitea()" [connector]="giteaConnector" />
    }
    @if (board.connected() && !only()) {
      <app-pull-request-board-card />
      <app-review-prompt-card />
      <app-babysitter-card />
      <app-automerge-card />
    }
  `,
  styleUrl: './settings-section.css',
  styles: `
    :host {
      gap: var(--space-6);
    }
  `,
})
export class GitServerSettings {
  /** Shows the connection of one server alone, without the tabs, the board and babysitter cards. */
  readonly only = input<GitServer>();
  private readonly reviews = inject(ReviewsStore);
  private readonly connections = inject(ConnectionsStore);
  protected readonly board = inject(PullRequestBoardStore);
  protected readonly fields = GIT_SERVER_FIELDS;
  protected readonly servers: ServiceTab<GitServer>[] = [
    { identifier: 'github', ...GITHUB_FIELDS },
    { identifier: 'gitlab', ...GITLAB_FIELDS },
    { identifier: 'gitea', ...GITEA_FIELDS },
  ];
  protected readonly chosen = signal<GitServer | undefined>(undefined);
  protected readonly githubConnector = this.connectorOf('github');
  protected readonly gitlabConnector = this.connectorOf('gitlab');
  protected readonly giteaConnector = this.connectorOf('gitea');

  protected readonly github = computed<ConnectionState>(() => {
    const github = this.reviews.configuration().github;
    return {
      siteUrl: github.enterpriseUrl,
      user: '',
      hasToken: github.hasToken,
      saved: github.hasToken || github.enterpriseUrl !== '',
      borrowedFrom: github.cliInstalled ? 'GitHub CLI' : undefined,
    };
  });

  protected readonly gitlab = computed<ConnectionState>(() => {
    const gitlab = this.reviews.configuration().gitlab;
    return {
      siteUrl: gitlab.siteUrl,
      user: '',
      hasToken: gitlab.hasToken,
      saved: gitlab.hasToken || gitlab.siteUrl !== '',
      borrowedFrom: gitlab.cliInstalled ? 'GitLab CLI' : undefined,
    };
  });

  protected readonly gitea = computed<ConnectionState>(() => {
    const gitea = this.reviews.configuration().gitea;
    return {
      siteUrl: gitea.siteUrl,
      user: '',
      hasToken: gitea.hasToken,
      saved: gitea.siteUrl !== '' || gitea.hasToken,
    };
  });

  protected shows(server: GitServer): boolean {
    return (this.only() ?? this.chosen()) === server;
  }

  private connectorOf(service: GitServer): Connector {
    return {
      save: (request) => this.reviews.save({ service, ...request }),
      test: () => this.connections.test(service),
      disconnect: () => this.reviews.disconnect(service),
    };
  }
}

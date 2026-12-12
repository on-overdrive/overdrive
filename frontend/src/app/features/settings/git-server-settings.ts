import { Component, computed, inject, input } from '@angular/core';
import { ReviewsStore, type ReviewService } from '@core/integrations/reviews-store';
import { PullRequestBoardStore } from '@features/pull-request-board/pull-request-board-store';
import { AutomergeCard } from './automerge-card';
import { BabysitterCard } from './babysitter-card';
import { PullRequestBoardCard } from './pull-request-board-card';
import { ReviewPromptCard } from './review-prompt-card';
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
};

/** Connects the servers hosting the repositories: GitHub, GitLab and Gitea. */
@Component({
  selector: 'app-git-server-settings',
  imports: [ConnectionCard, PullRequestBoardCard, ReviewPromptCard, BabysitterCard, AutomergeCard],
  template: `
    <app-connection-card [fields]="githubFields" [state]="github()" [connector]="githubConnector" />
    <app-connection-card [fields]="gitlabFields" [state]="gitlab()" [connector]="gitlabConnector" />
    <app-connection-card [fields]="giteaFields" [state]="gitea()" [connector]="giteaConnector" />
    @if (board.connected() && !connectionsOnly()) {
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
  /** Shows the connections alone, without the board and babysitter cards. */
  readonly connectionsOnly = input(false);
  private readonly reviews = inject(ReviewsStore);
  protected readonly board = inject(PullRequestBoardStore);
  protected readonly githubFields = GITHUB_FIELDS;
  protected readonly gitlabFields = GITLAB_FIELDS;
  protected readonly giteaFields = GITEA_FIELDS;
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

  private connectorOf(service: ReviewService): Connector {
    return {
      save: (request) => this.reviews.save({ service, ...request }),
      test: () => this.reviews.testConnection(service),
      disconnect: () => this.reviews.disconnect(service),
    };
  }
}

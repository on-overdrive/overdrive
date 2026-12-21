import { Component, inject, input, signal } from '@angular/core';
import type { GitServer } from '@core/integrations/reviews-store';
import { PullRequestBoardStore } from '@features/pull-request-board/pull-request-board-store';
import { AutomergeCard } from './automerge-card';
import { BabysitterCard } from './babysitter-card';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import type { ConnectionFields } from './connection-card';
import { GitAccountList } from './git-account-list';
import { ProjectAccountCard } from './project-account-card';
import { PullRequestBoardCard } from './pull-request-board-card';
import { ReviewPromptCard } from './review-prompt-card';
import { ServiceTabs, type ServiceTab } from './service-tabs';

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
  tokenAdvice: 'To reach private repositories, choose “All” rather than “Public only”',
};

/** What each server is, and what its connection asks for. */
export const GIT_SERVER_FIELDS: Record<GitServer, ConnectionFields> = {
  github: GITHUB_FIELDS,
  gitlab: GITLAB_FIELDS,
  gitea: GITEA_FIELDS,
};

/** Connects the servers hosting the repositories, one tab each, and tells the account of each project. */
@Component({
  selector: 'app-git-server-settings',
  imports: [
    TranslatePipe,
    ServiceTabs,
    GitAccountList,
    ProjectAccountCard,
    PullRequestBoardCard,
    ReviewPromptCard,
    BabysitterCard,
    AutomergeCard,
  ],
  template: `
    @if (!only()) {
      <app-service-tabs [services]="servers" [(chosen)]="chosen" />
    }
    <!-- Each server has a list of its own: an account being added stays with it. -->
    @switch (only() ?? chosen()) {
      @case ('github') {
        <app-git-account-list server="github" [fields]="fields.github" />
      }
      @case ('gitlab') {
        <app-git-account-list server="gitlab" [fields]="fields.gitlab" />
      }
      @case ('gitea') {
        <app-git-account-list server="gitea" [fields]="fields.gitea" />
      }
    }
    @if (board.connected() && !only()) {
      <header class="shared">
        <h3>{{ 'Pull requests' | t }}</h3>
        <p>{{ 'These settings apply to every server and account.' | t }}</p>
      </header>
      <app-project-account-card />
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
    /* Parts the accounts of the chosen tab from what all servers share. */
    .shared {
      margin-top: var(--space-5);
      padding-top: var(--space-7);
      border-top: 1px solid var(--color-border);
    }
    .shared p {
      margin-top: var(--space-2);
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
  `,
})
export class GitServerSettings {
  /** Shows the connection of one server alone, without the tabs, the board and babysitter cards. */
  readonly only = input<GitServer>();
  protected readonly board = inject(PullRequestBoardStore);
  protected readonly fields = GIT_SERVER_FIELDS;
  protected readonly servers: ServiceTab<GitServer>[] = [
    { identifier: 'github', ...GITHUB_FIELDS },
    { identifier: 'gitlab', ...GITLAB_FIELDS },
    { identifier: 'gitea', ...GITEA_FIELDS },
  ];
  protected readonly chosen = signal<GitServer | undefined>(undefined);
}

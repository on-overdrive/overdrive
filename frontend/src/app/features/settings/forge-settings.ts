import { Component, computed, inject } from '@angular/core';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ConnectionForm, type ConnectionFields } from './connection-form';

const GITHUB_FIELDS: ConnectionFields = {
  service: 'github',
  siteLabel: 'Enterprise server',
  sitePlaceholder: 'https://github.acme.com',
  siteHint: 'Leave it empty for github.com alone.',
  siteOptional: true,
  withUser: false,
  tokenHint: 'A token with the repo scope.',
  tokenPage: (siteUrl) =>
    `${siteUrl || 'https://github.com'}/settings/tokens/new?scopes=repo&description=Overdrive`,
};

const GITEA_FIELDS: ConnectionFields = {
  service: 'gitea',
  siteLabel: 'Site',
  sitePlaceholder: 'https://gitea.acme.com',
  siteHint: 'Forgejo works too.',
  siteOptional: false,
  withUser: false,
  tokenHint: 'A token that can read and write repositories.',
  tokenPage: (siteUrl) => (siteUrl ? `${siteUrl}/user/settings/applications` : ''),
};

/** Connects GitHub and Gitea, where the pull requests of branches live. */
@Component({
  selector: 'app-forge-settings',
  imports: [ConnectionForm],
  template: `
    <section>
      <h3>GitHub</h3>
      <p class="muted">
        Shows the pull request and the checks of each branch, and opens pull requests from the
        Commit tab.
        @if (github().cliInstalled && !github().hasToken) {
          Without a token, Overdrive borrows the login of the GitHub CLI (gh auth login).
        }
      </p>
      <app-connection-form
        [fields]="githubFields"
        [savedSiteUrl]="github().enterpriseUrl"
        [hasToken]="github().hasToken"
        [connected]="github().hasToken || github().enterpriseUrl !== ''"
      />
    </section>
    <section>
      <h3>Gitea</h3>
      <p class="muted">Shows and opens the pull requests of branches on a Gitea site.</p>
      <app-connection-form
        [fields]="giteaFields"
        [savedSiteUrl]="gitea().siteUrl"
        [hasToken]="gitea().hasToken"
        [connected]="gitea().siteUrl !== '' || gitea().hasToken"
      />
    </section>
  `,
  styleUrl: './settings-section.css',
  styles: `
    section {
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
    }
  `,
})
export class ForgeSettings {
  private readonly reviews = inject(ReviewsStore);
  protected readonly github = computed(() => this.reviews.configuration().github);
  protected readonly gitea = computed(() => this.reviews.configuration().gitea);
  protected readonly githubFields = GITHUB_FIELDS;
  protected readonly giteaFields = GITEA_FIELDS;
}

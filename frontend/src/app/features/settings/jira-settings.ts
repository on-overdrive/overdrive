import { Component, effect, inject, signal } from '@angular/core';
import { Browser } from '@wailsio/runtime';
import { JiraStore } from '@core/integrations/jira-store';
import { onMacOS } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';

const API_TOKENS_PAGE = 'https://id.atlassian.com/manage-profile/security/api-tokens';

/** Connects a Jira site, so a task can start from an issue. */
@Component({
  selector: 'app-jira-settings',
  template: `
    <h3>Jira</h3>
    <p class="muted">
      Type or paste an issue key or link when you create a task: Overdrive fills in its summary,
      names the branch after it and gives the description to the agent.
    </p>
    <form (submit)="$event.preventDefault(); saveAndTest()">
      <label class="field">
        <span class="field-label">Site</span>
        <input
          class="text-input"
          placeholder="https://acme.atlassian.net"
          spellcheck="false"
          [value]="siteUrl()"
          (input)="siteUrl.set($any($event.target).value)"
        />
      </label>
      <label class="field">
        <span class="field-label">Email</span>
        <input
          class="text-input"
          type="email"
          placeholder="you@acme.com"
          [value]="email()"
          (input)="email.set($any($event.target).value)"
        />
        <span class="field-hint">Leave it empty for a personal access token of Jira Server.</span>
      </label>
      <label class="field">
        <span class="field-label">API token</span>
        <input
          class="text-input"
          type="password"
          autocomplete="off"
          [placeholder]="jira.configuration().hasToken ? 'Saved — type to replace it' : ''"
          [value]="token()"
          (input)="token.set($any($event.target).value)"
        />
        <span class="field-hint">
          {{ tokenStorage }}
          <button type="button" class="link" (click)="openTokensPage()">Create an API token</button>
        </span>
      </label>
      <div class="actions">
        <button type="submit" class="button primary" [disabled]="busy() || siteUrl().trim() === ''">
          {{ busy() ? 'Connecting…' : 'Save and test' }}
        </button>
        @if (jira.connected()) {
          <button type="button" class="button" [disabled]="busy()" (click)="disconnect()">
            Disconnect
          </button>
        }
        @if (status(); as status) {
          <span class="status" [class.failed]="status.failed">{{ status.message }}</span>
        }
      </div>
    </form>
  `,
  styleUrl: './settings-section.css',
  styles: `
    form {
      display: flex;
      flex-direction: column;
      gap: var(--space-5);
      max-width: 440px;
    }
    .actions {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }
    .status {
      color: var(--color-success);
      font-size: var(--text-sm);
    }
    .status.failed {
      color: var(--color-danger);
    }
    .link {
      padding: 0;
      border: none;
      background: none;
      color: var(--color-text-muted);
      font-size: inherit;
      text-decoration: underline;
      text-underline-offset: 2px;
      cursor: pointer;
    }
  `,
})
export class JiraSettings {
  protected readonly jira = inject(JiraStore);
  protected readonly siteUrl = signal('');
  protected readonly email = signal('');
  protected readonly token = signal('');
  protected readonly busy = signal(false);
  protected readonly tokenStorage = onMacOS()
    ? 'Kept in the macOS Keychain.'
    : 'Kept in a file only you can read.';
  protected readonly status = signal<{ message: string; failed: boolean } | undefined>(undefined);

  constructor() {
    effect(() => {
      const configuration = this.jira.configuration();
      this.siteUrl.set(configuration.siteUrl);
      this.email.set(configuration.email);
    });
  }

  protected async saveAndTest(): Promise<void> {
    this.busy.set(true);
    this.status.set(undefined);
    try {
      await this.jira.save({ siteUrl: this.siteUrl(), email: this.email(), token: this.token() });
      this.token.set('');
      const account = await this.jira.testConnection();
      this.status.set({ message: `Connected as ${account.displayName}`, failed: false });
    } catch (error) {
      this.status.set({ message: readFailure(error).message, failed: true });
    } finally {
      this.busy.set(false);
    }
  }

  protected async disconnect(): Promise<void> {
    this.busy.set(true);
    try {
      await this.jira.disconnect();
      this.status.set(undefined);
    } catch (error) {
      this.status.set({ message: readFailure(error).message, failed: true });
    } finally {
      this.busy.set(false);
    }
  }

  protected openTokensPage(): void {
    void Browser.OpenURL(API_TOKENS_PAGE);
  }
}

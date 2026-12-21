import { Component, computed, effect, inject, input, signal, untracked } from '@angular/core';
import type { GitAccount } from '@backend/features/reviews';
import { ConnectionsStore } from '@core/integrations/connections-store';
import {
  COMMAND_LINE_ACCOUNTS,
  ReviewsStore,
  type GitServer,
} from '@core/integrations/reviews-store';
import { readFailure } from '@core/runtime/failure';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import {
  ConnectionCard,
  type ConnectionFields,
  type ConnectionState,
  type Connector,
} from './connection-card';
import { GitAccountIdentity } from './git-account-identity';
import { GitAccountRow, type AccountStatus, type AccountView } from './git-account-row';

/** The command line tool that lends its login, by server. */
const LENDERS: Partial<Record<GitServer, string>> = { github: 'GitHub CLI', gitlab: 'GitLab CLI' };

/** The public site of a server, used by the accounts without an address. */
const PUBLIC_HOSTS: Partial<Record<GitServer, string>> = {
  github: 'github.com',
  gitlab: 'gitlab.com',
};

const NEW_ACCOUNT: ConnectionState = { siteUrl: '', user: '', hasToken: false, saved: false };

/** The outcome of the latest test of an account. */
interface AccountTest {
  status: AccountStatus;
  login: string;
  failure: string;
}

/**
 * The accounts of a server, as many as the user needs, with a button to add
 * another one. The form opens by itself when there is none.
 */
@Component({
  selector: 'app-git-account-list',
  imports: [TranslatePipe, Icon, ConnectionCard, GitAccountIdentity, GitAccountRow],
  template: `
    <header>
      <span class="heading">
        <h3>{{ '{service} accounts' | t: { service: fields().title } }}</h3>
        <p>
          {{
            'Add as many as you need, such as a work and a personal one. Each project uses the account that matches its repository.'
              | t
          }}
        </p>
      </span>
      @if (accounts().length > 0) {
        <button
          type="button"
          class="button"
          [class.primary]="!adding()"
          (click)="adding.set(!adding())"
        >
          @if (adding()) {
            {{ 'Cancel' | t }}
          } @else {
            <app-icon name="plus" [size]="14" /> {{ 'Add an account' | t }}
          }
        </button>
      }
    </header>
    @if (adding() || accounts().length === 0) {
      <app-connection-card [fields]="fields()" [state]="newAccount" [connector]="newConnector" />
    }
    @if (accounts().length > 0) {
      <div class="card">
        @for (account of accounts(); track account.id) {
          <app-git-account-row
            [icon]="fields().icon"
            [account]="account"
            [editing]="editing() === account.id"
            (toggled)="toggle(account.id)"
          />
        }
      </div>
    }
    @if (edited(); as account) {
      <app-connection-card
        [fields]="fields()"
        [state]="account.state"
        [connector]="account.connector"
      />
      <app-git-account-identity [account]="account.saved" [service]="fields().title" />
    }
  `,
  styleUrl: './settings-card.css',
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-5);
    }
    header {
      display: flex;
      align-items: center;
      gap: var(--space-6);
    }
    .heading {
      flex: 1;
      min-width: 0;
    }
    h3,
    p {
      margin: 0;
    }
    h3 {
      color: var(--color-text-strong);
      font-size: var(--text-md);
      font-weight: 600;
    }
    p {
      margin-top: var(--space-2);
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
      line-height: 1.5;
    }
    header .button {
      flex: none;
    }
    app-git-account-row + app-git-account-row {
      border-top: 1px solid var(--color-border);
    }
  `,
})
export class GitAccountList {
  readonly server = input.required<GitServer>();
  readonly fields = input.required<ConnectionFields>();
  private readonly reviews = inject(ReviewsStore);
  private readonly connections = inject(ConnectionsStore);
  protected readonly adding = signal(false);
  /** The account whose form is open, if any. */
  protected readonly editing = signal('');
  private readonly tests = signal<Record<string, AccountTest>>({});
  /** Counts the tests of each account: only the latest one tells its state. */
  private readonly testCounts = new Map<string, number>();
  protected readonly newAccount = NEW_ACCOUNT;

  private readonly saved = computed(() => this.reviews.accountsOf(this.server()));

  protected readonly accounts = computed<AccountView[]>(() => {
    const saved = this.saved().map((account) => this.viewOf(account));
    const lent = this.lentAccount();
    return lent ? [...saved, lent] : saved;
  });

  /**
   * The login the command line tool lends, left out when the tool is logged
   * out or when the same account is saved.
   */
  private readonly lentAccount = computed<AccountView | undefined>(() => {
    const id = COMMAND_LINE_ACCOUNTS[this.server()];
    const test = id ? this.tests()[id] : undefined;
    if (!id || !test || test.status === 'failed' || !this.reviews.lendsLogin(this.server())) {
      return undefined;
    }
    const known = this.saved().some(
      (account) =>
        account.siteUrl === '' && this.loginOf(account).toLowerCase() === test.login.toLowerCase(),
    );
    const host = PUBLIC_HOSTS[this.server()] ?? '';
    return known && test.login
      ? undefined
      : { id, name: test.login || host, host, ...outcomeOf(test), lentBy: LENDERS[this.server()] };
  });

  protected readonly edited = computed(() => {
    const account = this.saved().find((candidate) => candidate.id === this.editing());
    return (
      account && {
        saved: account,
        state: this.stateOf(account),
        connector: this.connectorOf(account.id),
      }
    );
  });

  protected readonly newConnector: Connector = {
    save: async (request) => {
      await this.saveAccount('', request);
      this.adding.set(false);
    },
    test: () => this.connections.test(this.server()),
    disconnect: () => Promise.resolve(),
  };

  constructor() {
    // Each account is tested when it appears and when its address changes.
    const testable = computed(() => {
      const lent = COMMAND_LINE_ACCOUNTS[this.server()];
      return [
        ...this.saved().map((account) => `${account.id}|${account.siteUrl}|${account.hasToken}`),
        ...(lent && this.reviews.lendsLogin(this.server()) ? [lent] : []),
      ].join('\n');
    });
    let tested = new Set<string>();
    effect(() => {
      const keys = new Set(testable().split('\n').filter(Boolean));
      const changed = [...keys].filter((key) => !tested.has(key));
      tested = keys;
      untracked(() => {
        for (const key of changed) {
          // The row shows the failure.
          this.test(key.split('|')[0]).catch(() => undefined);
        }
      });
    });
  }

  protected toggle(accountId: string): void {
    this.editing.update((editing) => (editing === accountId ? '' : accountId));
  }

  private connectorOf(accountId: string): Connector {
    return {
      save: (request) => this.saveAccount(accountId, request),
      test: () => this.test(accountId),
      disconnect: () => this.reviews.removeAccount(accountId),
    };
  }

  private saveAccount(id: string, request: { siteUrl: string; token: string }): Promise<void> {
    const { siteUrl, token } = request;
    return this.reviews.saveAccount({ id, provider: this.server(), siteUrl, token });
  }

  private async test(accountId: string): Promise<string> {
    const count = (this.testCounts.get(accountId) ?? 0) + 1;
    this.testCounts.set(accountId, count);
    const settle = (status: AccountStatus, login = '', failure = ''): void => {
      if (this.testCounts.get(accountId) === count) {
        this.tests.update((tests) => ({ ...tests, [accountId]: { status, login, failure } }));
      }
    };
    settle('checking');
    try {
      const login = await this.connections.testAccount(this.server(), accountId);
      settle('connected', login);
      return login;
    } catch (error) {
      settle('failed', '', readFailure(error).message);
      throw error;
    }
  }

  private viewOf(account: GitAccount): AccountView {
    const host = hostOf(account.siteUrl) || (PUBLIC_HOSTS[this.server()] ?? '');
    return {
      id: account.id,
      name: this.loginOf(account) || host,
      host,
      ...outcomeOf(this.tests()[account.id]),
    };
  }

  private loginOf(account: GitAccount): string {
    return this.tests()[account.id]?.login || account.login;
  }

  private stateOf(account: GitAccount): ConnectionState {
    return {
      siteUrl: account.siteUrl,
      user: '',
      hasToken: account.hasToken,
      saved: true,
      borrowedFrom: account.hasToken ? undefined : LENDERS[this.server()],
    };
  }
}

function outcomeOf(test: AccountTest | undefined): { status: AccountStatus; failure: string } {
  return { status: test?.status ?? 'checking', failure: test?.failure ?? '' };
}

function hostOf(siteUrl: string): string {
  return URL.canParse(siteUrl) ? new URL(siteUrl).host : siteUrl;
}

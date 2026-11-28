import { Component, computed, effect, input, signal, untracked } from '@angular/core';
import { Browser } from '@wailsio/runtime';
import { onMacOS } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { Icon, type IconName } from '@shared/icon';
import { IconButton } from '@shared/icon-button';

/** What a service is, and what its connection asks for besides a token. */
export interface ConnectionFields {
  icon: IconName;
  title: string;
  /** A few words on what the connection brings. */
  summary: string;
  siteLabel: string;
  sitePlaceholder: string;
  /** Whether the site may be left empty, as github.com needs none. */
  siteOptional: boolean;
  /** The label of the user field, for services that ask for one. */
  userLabel?: string;
  userPlaceholder?: string;
  userOptional?: boolean;
  /** The page of the service where a token is created, empty without a site. */
  tokenPage: (siteUrl: string) => string;
}

/** The saved connection of a service, without its token. */
export interface ConnectionState {
  siteUrl: string;
  user: string;
  hasToken: boolean;
  /** Whether something is saved, to test and to forget. */
  saved: boolean;
  /** A login used when no token is saved, such as the GitHub CLI's. */
  borrowedFrom?: string;
}

/** Saves, tests and forgets the connection of a service. */
export interface Connector {
  save(request: { siteUrl: string; user: string; token: string }): Promise<void>;
  /** Returns the name of the account the connection uses. */
  test(): Promise<string>;
  disconnect(): Promise<void>;
}

type StatusKind = 'idle' | 'checking' | 'connected' | 'failed';

/** A service in the settings: its connection state, and the form to change it. */
@Component({
  selector: 'app-connection-card',
  imports: [Icon, IconButton],
  templateUrl: './connection-card.html',
  styleUrl: './connection-card.css',
})
export class ConnectionCard {
  readonly fields = input.required<ConnectionFields>();
  readonly state = input.required<ConnectionState>();
  readonly connector = input.required<Connector>();

  protected readonly siteUrl = signal('');
  protected readonly user = signal('');
  protected readonly token = signal('');
  protected readonly busy = signal(false);
  protected readonly statusKind = signal<StatusKind>('idle');
  protected readonly account = signal('');
  protected readonly failure = signal('');
  protected readonly tokenStorage = onMacOS()
    ? 'Kept in the macOS Keychain'
    : 'Kept in a file only you can read';

  protected readonly testable = computed(
    () => this.state().saved || this.state().borrowedFrom !== undefined,
  );
  protected readonly dirty = computed(
    () =>
      this.siteUrl().trim() !== this.state().siteUrl ||
      this.user().trim() !== this.state().user ||
      this.token().trim() !== '',
  );
  protected readonly canSave = computed(() => {
    const fields = this.fields();
    return (
      this.dirty() &&
      !this.busy() &&
      (fields.siteOptional || this.siteUrl().trim() !== '') &&
      (!fields.userLabel || fields.userOptional || this.user().trim() !== '')
    );
  });
  protected readonly statusText = computed(() => {
    switch (this.statusKind()) {
      case 'checking':
        return 'Checking…';
      case 'connected':
        return `Connected as ${this.account()}`;
      case 'failed':
        return 'Connection failed';
      default:
        return 'Not connected';
    }
  });
  /** Where the connection comes from, when it is not a saved token. */
  protected readonly statusDetail = computed(() => {
    const state = this.state();
    return this.statusKind() === 'connected' && !state.hasToken && state.borrowedFrom
      ? `Through the ${state.borrowedFrom} login`
      : '';
  });
  protected readonly tokenPlaceholder = computed(() => {
    const state = this.state();
    if (state.hasToken) {
      return '•••••••• saved — type to replace';
    }
    return state.borrowedFrom ? `Optional, the ${state.borrowedFrom} login is used` : '';
  });

  constructor() {
    // The saved values fill the form, and a saved connection is tested.
    effect(() => {
      const state = this.state();
      untracked(() => {
        this.siteUrl.set(state.siteUrl);
        this.user.set(state.user);
      });
    });
    const testKey = computed(() => {
      const state = this.state();
      return `${state.saved}|${state.borrowedFrom}|${state.siteUrl}|${state.user}|${state.hasToken}`;
    });
    effect(() => {
      testKey();
      untracked(() => (this.testable() ? void this.test() : this.statusKind.set('idle')));
    });
  }

  protected async test(): Promise<void> {
    this.statusKind.set('checking');
    this.failure.set('');
    try {
      this.account.set(await this.connector().test());
      this.statusKind.set('connected');
    } catch (error) {
      // A borrowed login that does not work is simply no connection.
      if (this.state().saved) {
        this.statusKind.set('failed');
        this.failure.set(readFailure(error).message);
      } else {
        this.statusKind.set('idle');
      }
    }
  }

  protected async save(): Promise<void> {
    if (!this.canSave()) {
      return;
    }
    await this.during(async () => {
      await this.connector().save({
        siteUrl: this.siteUrl().trim(),
        user: this.user().trim(),
        token: this.token().trim(),
      });
      this.token.set('');
      await this.test();
    });
  }

  protected disconnect(): Promise<void> {
    return this.during(() => this.connector().disconnect());
  }

  protected openTokenPage(): void {
    const page = this.fields().tokenPage(this.siteUrl().trim().replace(/\/+$/, ''));
    if (page) {
      void Browser.OpenURL(page);
    } else {
      this.failure.set(`Enter the ${this.fields().siteLabel.toLowerCase()} first`);
    }
  }

  private async during(operation: () => Promise<void>): Promise<void> {
    this.busy.set(true);
    this.failure.set('');
    try {
      await operation();
    } catch (error) {
      this.statusKind.set('failed');
      this.failure.set(readFailure(error).message);
    } finally {
      this.busy.set(false);
    }
  }
}

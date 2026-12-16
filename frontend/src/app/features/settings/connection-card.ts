import { Component, computed, effect, inject, input, signal, untracked } from '@angular/core';
import { Browser } from '@wailsio/runtime';
import { onMacOS } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { Icon, type IconName } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { I18nStore } from '@shared/i18n/i18n-store';
import { isSaveShortcut } from '@shared/save-shortcut';

/** A permission to give a token, named as the page creating the token does. */
export interface TokenPermission {
  name: string;
  access: 'Read' | 'Read and write';
}

/** What a service is, and what its connection asks for besides a token. */
export interface ConnectionFields {
  icon: IconName;
  title: string;
  /** A few words on what the connection brings. */
  summary: string;
  /** The label of the site field, for services that ask for one. */
  siteLabel?: string;
  sitePlaceholder?: string;
  /** Whether the site may be left empty, as github.com needs none. */
  siteOptional: boolean;
  /** The label of the user field, for services that ask for one. */
  userLabel?: string;
  userPlaceholder?: string;
  userOptional?: boolean;
  /** The page of the service where a token is created, empty without a site. */
  tokenPage: (siteUrl: string, user: string) => string;
  /** What the token needs, for a page that cannot be opened with it chosen already. */
  tokenPermissions?: TokenPermission[];
  /** What else to choose on that page. */
  tokenAdvice?: string;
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
  imports: [TranslatePipe, Icon, IconButton],
  templateUrl: './connection-card.html',
  styleUrl: './connection-card.css',
})
export class ConnectionCard {
  readonly fields = input.required<ConnectionFields>();
  readonly state = input.required<ConnectionState>();
  readonly connector = input.required<Connector>();
  private readonly i18n = inject(I18nStore);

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
      (fields.siteOptional || !fields.siteLabel || this.siteUrl().trim() !== '') &&
      (!fields.userLabel || fields.userOptional || this.user().trim() !== '')
    );
  });
  protected readonly statusText = computed(() => {
    switch (this.statusKind()) {
      case 'checking':
        return this.i18n.t('Checking…');
      case 'connected':
        return this.i18n.t('Connected as {account}', { account: this.account() });
      case 'failed':
        return this.i18n.t('Connection failed');
      default:
        return this.i18n.t('Not connected');
    }
  });
  /** Where the connection comes from, when it is not a saved token. */
  protected readonly statusDetail = computed(() => {
    const state = this.state();
    return this.statusKind() === 'connected' && !state.hasToken && state.borrowedFrom
      ? this.i18n.t('Through the {source} login', { source: state.borrowedFrom })
      : '';
  });
  protected readonly tokenPlaceholder = computed(() => {
    const state = this.state();
    if (state.hasToken) {
      return this.i18n.t('•••••••• saved — type to replace');
    }
    return state.borrowedFrom
      ? this.i18n.t('Optional, the {source} login is used', { source: state.borrowedFrom })
      : '';
  });

  constructor() {
    // The saved values fill the form, and a saved connection is tested. Each is
    // followed on its own, so that reading the settings again, as when another
    // account is saved, keeps what is being typed.
    const savedSiteUrl = computed(() => this.state().siteUrl);
    const savedUser = computed(() => this.state().user);
    effect(() => this.siteUrl.set(savedSiteUrl()));
    effect(() => this.user.set(savedUser()));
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

  protected saveOnShortcut(event: KeyboardEvent): void {
    if (isSaveShortcut(event)) {
      event.preventDefault();
      void this.save();
    }
  }

  protected disconnect(): Promise<void> {
    return this.during(() => this.connector().disconnect());
  }

  protected openTokenPage(): void {
    const page = this.fields().tokenPage(
      this.siteUrl().trim().replace(/\/+$/, ''),
      this.user().trim(),
    );
    if (page) {
      void Browser.OpenURL(page);
    } else {
      this.failure.set(
        this.i18n.t('Enter the {field} first', {
          field: this.i18n.t(this.fields().siteLabel ?? 'Site').toLowerCase(),
        }),
      );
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

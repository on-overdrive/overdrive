import { computed, Injectable, signal } from '@angular/core';
import {
  Service as ClaudeAccountsService,
  type Account,
  type Status,
} from '@backend/features/claudeaccounts';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** The account of the folder Claude Code uses on its own, as the backend names it. */
const HOME_ACCOUNT = 'home';

/** The agent whose Claude account can be chosen. */
export const ACCOUNT_PROVIDER = 'claude-code';

/**
 * The Claude accounts Claude Code signs in with, such as a personal and a
 * work subscription. One is the default account, that of the projects which
 * chose none.
 */
@Injectable({ providedIn: 'root' })
export class ClaudeAccountsStore {
  readonly accounts = signal<Account[]>([]);
  /** Where each account stands with Claude Code, by identifier, once read. */
  readonly statuses = signal<Record<string, Status>>({});
  /** The browsers a sign-in can open in; empty where it cannot be chosen. */
  readonly browsers = signal<string[]>([]);
  /** Whether there is more than one account: only then is there a choice to show. */
  readonly configured = computed(() => this.accounts().length > 1);
  /** The account of the projects which chose none. */
  readonly defaultAccount = computed(
    () => this.accounts().find((account) => account.default) ?? this.accounts()[0],
  );

  constructor() {
    void this.refresh();
  }

  async refresh(): Promise<void> {
    if (inDesktopHost()) {
      this.accounts.set((await ClaudeAccountsService.List()) ?? []);
    }
  }

  async readBrowsers(): Promise<void> {
    if (inDesktopHost()) {
      this.browsers.set((await ClaudeAccountsService.Browsers()) ?? []);
    }
  }

  /** Chooses the browser an account signs in from; empty for the default browser. */
  async setBrowser(identifier: string, browser: string): Promise<void> {
    await ClaudeAccountsService.SetBrowser(identifier, browser);
    await this.refresh();
  }

  /** Asks Claude Code whether each account is signed in. */
  async readStatuses(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    await Promise.all(
      this.accounts().map(async (account) => {
        try {
          const status = await ClaudeAccountsService.Status(account.identifier);
          this.statuses.update((statuses) => ({ ...statuses, [account.identifier]: status }));
        } catch {
          // Without Claude Code, no account tells its sign-in.
        }
      }),
    );
  }

  /**
   * The account a session recorded with the one given ran with: none was the
   * home account, the folder of Claude Code itself.
   */
  ranWith(identifier: string): string {
    return identifier || HOME_ACCOUNT;
  }

  /** The account given, or the default one in place of none, or of one that no longer exists. */
  resolve(identifier: string): string {
    return this.accounts().some((account) => account.identifier === identifier)
      ? identifier
      : (this.defaultAccount()?.identifier ?? HOME_ACCOUNT);
  }

  async setDefault(identifier: string): Promise<void> {
    await ClaudeAccountsService.SetDefault(identifier);
    await this.refresh();
  }

  async add(name: string): Promise<Account> {
    const account = await ClaudeAccountsService.Add(name);
    await this.refresh();
    return account;
  }

  async rename(identifier: string, name: string): Promise<void> {
    await ClaudeAccountsService.Rename(identifier, name);
    await this.refresh();
  }

  async remove(identifier: string): Promise<void> {
    await ClaudeAccountsService.Remove(identifier);
    await this.refresh();
  }

  /** Starts the sign-in of an account in a terminal. */
  signIn(identifier: string, terminalId: string): Promise<void> {
    return ClaudeAccountsService.Login(identifier, terminalId);
  }
}

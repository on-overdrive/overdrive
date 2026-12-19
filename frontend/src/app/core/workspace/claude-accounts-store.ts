import { computed, Injectable, signal } from '@angular/core';
import {
  Service as ClaudeAccountsService,
  type Account,
  type Status,
} from '@backend/features/claudeaccounts';
import { inDesktopHost } from '@core/runtime/desktop-host';

/**
 * The Claude accounts Claude Code signs in with, such as a personal and a
 * work subscription. The default one, whose identifier is empty, comes first.
 */
@Injectable({ providedIn: 'root' })
export class ClaudeAccountsStore {
  readonly accounts = signal<Account[]>([]);
  /** Where each account stands with Claude Code, by identifier, once read. */
  readonly statuses = signal<Record<string, Status>>({});
  /** The browsers a sign-in can open in; empty where it cannot be chosen. */
  readonly browsers = signal<string[]>([]);
  /** Whether the user added an account: only then is there a choice to show. */
  readonly configured = computed(() => this.accounts().length > 1);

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

  /** The name of an account; the default one for an account that no longer exists. */
  nameOf(identifier: string): string {
    const accounts = this.accounts();
    return (
      accounts.find((account) => account.identifier === identifier)?.name ?? accounts[0]?.name ?? ''
    );
  }

  /** The account, or the default one when it no longer exists. */
  known(identifier: string): string {
    return this.accounts().some((account) => account.identifier === identifier) ? identifier : '';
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

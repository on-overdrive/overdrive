import { Component, computed, effect, inject, signal, untracked } from '@angular/core';
import type { Account } from '@backend/features/claudeaccounts';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ClaudeAccountsStore } from '@core/workspace/claude-accounts-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';
import { GlobalRunsStore } from '@features/scripts/global-runs-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';

/**
 * The Claude accounts Claude Code signs in with, such as a personal and a
 * work subscription, and the account each project works with.
 */
@Component({
  selector: 'app-claude-accounts-card',
  imports: [TranslatePipe, SelectMenu, IconButton],
  templateUrl: './claude-accounts-card.html',
  styleUrls: ['../settings-card.css', './claude-accounts-card.css'],
})
export class ClaudeAccountsCard {
  protected readonly store = inject(ClaudeAccountsStore);
  protected readonly projects = inject(ProjectsStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly globalRuns = inject(GlobalRunsStore);
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly i18n = inject(I18nStore);

  protected readonly newName = signal('');
  /** The account signing in now, and the terminal it signs in from. */
  protected readonly signingIn = signal<string | undefined>(undefined);
  private signInTerminal = '';
  /** The default account first, which follows the one marked, then each account. */
  protected readonly options = computed<SelectMenuOption<string>[]>(() => [
    {
      value: '',
      label: this.i18n.t('Default account ({name})', {
        name: this.store.defaultAccount()?.name ?? '',
      }),
    },
    ...this.store.accounts().map((account) => ({ value: account.identifier, label: account.name })),
  ]);

  /** The default browser, then those installed; nothing to choose without any. */
  protected readonly browserOptions = computed<SelectMenuOption<string>[]>(() => {
    const browsers = this.store.browsers();
    if (browsers.length === 0) {
      return [];
    }
    return [
      { value: '', label: this.i18n.t('Default browser') },
      ...browsers.map((browser) => ({ value: browser, label: browser })),
    ];
  });

  constructor() {
    void this.store.refresh().then(() => this.store.readStatuses());
    void this.store.readBrowsers();
    // Once the sign-in ends, the account tells where it stands.
    effect(() => {
      if (this.signingIn() === undefined || !this.signInTerminal) {
        return;
      }
      if (!this.terminalStates.stateOf(this.signInTerminal).running) {
        untracked(() => {
          this.signingIn.set(undefined);
          void this.store.readStatuses();
        });
      }
    });
  }

  protected statusOf(account: Account): string {
    const status = this.store.statuses()[account.identifier];
    if (!status) {
      return 'Reading the sign-in…';
    }
    if (!status.signedIn) {
      return 'Not signed in';
    }
    return status.email ? 'Signed in as {email}' : 'Signed in';
  }

  protected async add(event: Event): Promise<void> {
    event.preventDefault();
    try {
      const account = await this.store.add(this.newName());
      this.newName.set('');
      await this.signIn(account);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async rename(account: Account, field: HTMLInputElement): Promise<void> {
    if (field.value.trim() === account.name) {
      return;
    }
    try {
      await this.store.rename(account.identifier, field.value);
    } catch (error) {
      field.value = account.name;
      this.toasts.showFailure(error);
    }
  }

  protected async remove(account: Account): Promise<void> {
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t('Remove the account {name}?', { name: account.name }),
      message: this.i18n.t(
        'Its projects go to the default account; its conversations still resume with it. Its folder stays, with its sign-in: {folder}',
        { folder: account.directory },
      ),
      confirmLabel: 'Remove',
      tone: 'danger',
    });
    if (!confirmed) {
      return;
    }
    try {
      await this.store.remove(account.identifier);
      await this.projects.refresh();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Signs an account in from a terminal of the scripts panel. */
  protected async signIn(account: Account): Promise<void> {
    const terminalId = crypto.randomUUID();
    try {
      await this.store.signIn(account.identifier, terminalId);
    } catch (error) {
      this.toasts.showFailure(error);
      return;
    }
    this.signInTerminal = terminalId;
    this.signingIn.set(account.identifier);
    await this.globalRuns.adopt(
      terminalId,
      this.i18n.t('Sign in to Claude ({name})', { name: account.name }),
      async () => {
        await this.signIn(account);
        return this.signInTerminal;
      },
    );
  }

  protected async chooseBrowser(account: Account, browser: string): Promise<void> {
    try {
      await this.store.setBrowser(account.identifier, browser);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** The account a project chose, or none when it no longer exists. */
  protected chosenAccount(account: string): string {
    return this.store.accounts().some((candidate) => candidate.identifier === account)
      ? account
      : '';
  }

  protected async makeDefault(account: Account): Promise<void> {
    try {
      await this.store.setDefault(account.identifier);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async choose(projectId: string, account: string): Promise<void> {
    try {
      await this.projects.setClaudeAccount(projectId, account);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

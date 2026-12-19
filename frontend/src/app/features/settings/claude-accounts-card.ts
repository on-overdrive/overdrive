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
import { IconButton } from '@shared/icon-button';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';

/**
 * The Claude accounts Claude Code signs in with, such as a personal and a
 * work subscription, and the account each project works with.
 */
@Component({
  selector: 'app-claude-accounts-card',
  imports: [TranslatePipe, SelectMenu, IconButton],
  template: `
    <section>
      <h3 class="card-title">{{ 'Claude accounts' | t }}</h3>
      <div class="card">
        @for (account of store.accounts(); track account.identifier) {
          <div class="row">
            <span class="row-text">
              <input
                class="input name"
                [attr.aria-label]="'Name of the account' | t"
                [value]="account.name"
                (change)="rename(account, $any($event.target))"
              />
              <span class="status-line">
                <span class="row-hint" [title]="account.directory">{{
                  statusOf(account)
                    | t: { email: store.statuses()[account.identifier]?.email ?? '' }
                }}</span>
                @if (store.configured()) {
                  @if (account.default) {
                    <span
                      class="badge"
                      [title]="'The account of the projects which chose none' | t"
                      >{{ 'Default' | t }}</span
                    >
                  } @else {
                    <button
                      type="button"
                      class="make-default"
                      [title]="'The account of the projects which chose none' | t"
                      (click)="makeDefault(account)"
                    >
                      {{ 'Make default' | t }}
                    </button>
                  }
                }
              </span>
            </span>
            <div class="actions">
              @if (browserOptions().length > 1) {
                <app-select-menu
                  [label]="'Browser of the sign-in of {name}' | t: { name: account.name }"
                  [attr.title]="
                    'The browser the sign-in opens in, such as the one signed in to this Claude account'
                      | t
                  "
                  [options]="browserOptions()"
                  [value]="account.browser"
                  (valueChange)="chooseBrowser(account, $event)"
                />
              }
              <button
                type="button"
                class="button small sign-in"
                [disabled]="signingIn() === account.identifier"
                (click)="signIn(account)"
              >
                {{
                  (store.statuses()[account.identifier]?.signedIn ? 'Sign in again' : 'Sign in') | t
                }}
              </button>
              @if (store.configured()) {
                <app-icon-button
                  icon="trash"
                  label="Remove"
                  tone="danger"
                  [size]="14"
                  (pressed)="remove(account)"
                />
              }
            </div>
          </div>
        }
        <form class="row" (submit)="add($event)">
          <input
            class="input"
            [placeholder]="'A name, such as Work' | t"
            [attr.aria-label]="'Name of the new account' | t"
            [value]="newName()"
            (input)="newName.set($any($event.target).value)"
          />
          <button type="submit" class="button small primary" [disabled]="!newName().trim()">
            {{ 'Add an account' | t }}
          </button>
        </form>
        <div class="row">
          <span class="row-hint">{{
            'Each account keeps its own sign-in, settings and conversations, in a folder of its own. A conversation always goes on with the account it began with; the Transfer button hands one over to another account.'
              | t
          }}</span>
        </div>
      </div>
    </section>
    @if (store.configured() && projects.projects().length > 0) {
      <section>
        <h3 class="card-title">{{ 'Account of each project' | t }}</h3>
        <div class="card">
          @for (project of projects.projects(); track project.id) {
            <div class="row">
              <span class="row-text">
                <span class="row-label">{{ project.name }}</span>
              </span>
              <app-select-menu
                [label]="'Claude account of {project}' | t: { project: project.name }"
                [options]="options()"
                [value]="chosenAccount(project.claudeAccount)"
                (valueChange)="choose(project.id, $event)"
              />
            </div>
          }
        </div>
      </section>
    }
  `,
  styleUrl: './settings-card.css',
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-6);
    }
    section {
      display: flex;
      flex-direction: column;
    }
    .name {
      width: 100%;
      max-width: 240px;
      font-weight: 600;
    }
    /* The controls of an account stay together, on its right, level with its
       name rather than with its status under it; they go under its name
       together when the card gets narrow. */
    .actions {
      display: flex;
      align-self: flex-start;
      flex: 0 1 auto;
      flex-wrap: wrap;
      align-items: center;
      justify-content: flex-end;
      gap: var(--space-3);
      margin-left: auto;
    }
    .actions app-select-menu {
      width: 150px;
    }
    /* Signed in or not, the controls of the accounts line up. */
    .sign-in {
      min-width: 7.5rem;
    }
    /* The status of an account, with its default marker after it: beside
       the name, the marker would make the names of different widths. */
    .status-line {
      display: flex;
      flex-wrap: wrap;
      align-items: baseline;
      gap: var(--space-1) var(--space-3);
      min-width: 0;
    }
    .make-default {
      padding: 0;
      border: 0;
      background: none;
      color: var(--color-text-subtle);
      font: inherit;
      font-size: var(--text-sm);
      text-decoration: underline;
      cursor: pointer;
    }
    .make-default:hover {
      color: var(--color-accent);
    }
    .badge {
      flex: none;
      white-space: nowrap;
      padding: 0 var(--space-3);
      border-radius: var(--radius-sm);
      background: var(--color-accent-soft);
      color: var(--color-accent);
      font-size: var(--text-xs);
      font-weight: 600;
    }
    form input {
      flex: 1;
    }
  `,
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

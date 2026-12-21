import { Component, computed, effect, inject, signal, untracked } from '@angular/core';
import type { ProjectAccount } from '@backend/features/reviews';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ProjectAvatar } from '@shared/project-avatar';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';

/** The choice that lets Overdrive find the account. */
const AUTOMATIC = '';

/**
 * Tells which account each project uses, where its server has several, and
 * whether its commits use the email of that account.
 */
@Component({
  selector: 'app-project-account-card',
  imports: [TranslatePipe, ProjectAvatar, SelectMenu],
  host: { '[hidden]': 'rows().length === 0' },
  template: `
    <h3 class="card-title">{{ 'Account of each project' | t }}</h3>
    <div class="card">
      @for (row of rows(); track row.project.id) {
        <div class="row">
          <span class="project">
            <app-project-avatar
              [name]="row.project.name"
              [color]="row.project.avatarColor"
              [letter]="row.project.avatarLetter"
              [size]="20"
            />
            <span class="row-text">
              <span class="row-label">{{ row.project.name }}</span>
              <span class="row-hint">{{ row.repository }}</span>
              @if (row.warning) {
                <span class="warning">{{ row.warning }}</span>
              }
            </span>
          </span>
          <app-select-menu
            [label]="'Account of {project}' | t: { project: row.project.name }"
            [options]="row.options"
            [value]="row.chosen"
            (valueChange)="choose(row.project.id, $event)"
          />
        </div>
      }
    </div>
    <p class="hint">
      {{
        'Automatic uses the account owning the repository, else the one that may push to it, and leaves your git configuration alone. A chosen account also writes its commit identity and SSH key in the repository.'
          | t
      }}
    </p>
  `,
  styleUrls: ['./settings-section.css', './settings-card.css'],
  styles: `
    :host {
      gap: 0;
    }
    :host([hidden]) {
      display: none;
    }
    .project {
      display: flex;
      flex: 1;
      align-items: center;
      gap: var(--space-4);
      min-width: 0;
    }
    app-select-menu {
      width: 240px;
    }
    .warning {
      color: var(--color-warning);
      font-size: var(--text-sm);
    }
    .hint {
      margin: var(--space-3) 0 0 var(--space-2);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
  `,
})
export class ProjectAccountCard {
  private readonly reviews = inject(ReviewsStore);
  private readonly projects = inject(ProjectsStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly accounts = signal<ProjectAccount[]>([]);
  /** Counts the readings: only the latest one is shown. */
  private reading = 0;

  protected readonly rows = computed(() => {
    const accounts = new Map(this.accounts().map((account) => [account.projectId, account]));
    return this.projects.visible().flatMap((project) => {
      const account = accounts.get(project.id);
      if (!account) {
        return [];
      }
      const { host, owner, name } = account.repository;
      return [
        {
          project,
          repository: `${host}/${owner}/${name}`,
          chosen: account.chosenId,
          options: this.optionsOf(account),
          warning: this.warningOf(account),
        },
      ];
    });
  });

  constructor() {
    // The accounts are looked for again when one is added, removed or named.
    const saved = computed(() =>
      (this.reviews.configuration().accounts ?? [])
        .map((account) => `${account.id}|${account.siteUrl}|${account.login}|${account.hasToken}`)
        .join('\n'),
    );
    effect(() => {
      saved();
      untracked(() => void this.read());
    });
  }

  protected async choose(projectId: string, accountId: string): Promise<void> {
    try {
      if (await this.confirmChanges(projectId, accountId)) {
        await this.reviews.setProjectAccount(projectId, accountId);
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
    await this.read();
  }

  /** Asks before replacing git settings the user set in the repository. */
  private async confirmChanges(projectId: string, accountId: string): Promise<boolean> {
    if (accountId === AUTOMATIC) {
      return true;
    }
    const changes = await this.reviews.identityChanges(projectId, accountId);
    if (changes.length === 0) {
      return true;
    }
    const lines = changes.map(({ key, current, next }) => `${key}: ${current} → ${next}`);
    return this.confirmations.ask({
      title: this.i18n.t('Replace the git settings of this project?'),
      message: `${this.i18n.t('The repository sets its own values. Overdrive puts them back when you choose Automatic again.')} ${lines.join(' · ')}`,
      confirmLabel: this.i18n.t('Replace'),
      tone: 'primary',
    });
  }

  /** Tells that an automatic project commits with another email than its account. */
  private warningOf(account: ProjectAccount): string {
    const accountEmail = account.used.email ?? '';
    const commitEmail = account.commitEmail ?? '';
    if (
      account.chosenId !== AUTOMATIC ||
      !accountEmail ||
      accountEmail.toLowerCase() === commitEmail.toLowerCase()
    ) {
      return '';
    }
    return this.i18n.t(
      'Commits use {email}, not the email of {account}. Choose the account to use it.',
      {
        email: commitEmail || this.i18n.t('no email'),
        account: account.used.login || accountEmail,
      },
    );
  }

  private optionsOf(account: ProjectAccount): SelectMenuOption<string>[] {
    const automatic =
      account.chosenId === AUTOMATIC && account.used.login
        ? this.i18n.t('Automatic ({account})', { account: account.used.login })
        : this.i18n.t('Automatic');
    return [
      { value: AUTOMATIC, label: automatic },
      ...(account.options ?? []).map((option) => ({
        value: option.id,
        label: option.login || this.i18n.t('Account that cannot be read'),
      })),
    ];
  }

  private async read(): Promise<void> {
    const reading = ++this.reading;
    try {
      const accounts = await this.reviews.projectAccounts();
      if (reading === this.reading) {
        this.accounts.set(accounts);
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

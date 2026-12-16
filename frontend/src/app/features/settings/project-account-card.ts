import { Component, computed, effect, inject, signal, untracked } from '@angular/core';
import type { ProjectAccount } from '@backend/features/reviews';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ProjectAvatar } from '@shared/project-avatar';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';

/** The choice that lets Overdrive find the account. */
const AUTOMATIC = '';

/** Tells which account each project uses, where its server has several. */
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
        'Automatic uses the account owning the repository, else the one that may push to it. Commits and pushes still use your git configuration.'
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
      await this.reviews.setProjectAccount(projectId, accountId);
    } catch (error) {
      this.toasts.showFailure(error);
    }
    await this.read();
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

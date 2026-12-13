import { Component, computed, inject, input } from '@angular/core';
import type { TokenHistory } from '@backend/features/usage';
import { ProjectsStore } from '@core/workspace/projects-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { dateOfDay } from './time-range';
import { firstDayOf, folderName, sharesOf, toolName } from './token-history';
import { TokenShareList, type ShareRow } from './token-share-list';

/** The key the backend gives the answers to a message of the user. */
const USER_MESSAGES_KEY = '';

/**
 * Where the tokens of a range went: to which project, which conversation,
 * which tool.
 */
@Component({
  selector: 'app-token-breakdown',
  imports: [TranslatePipe, TokenShareList],
  template: `
    <app-token-share-list title="Projects" [rows]="projects()" />
    <app-token-share-list title="Conversations" [rows]="conversations()" />
    <app-token-share-list
      title="Tools"
      [rows]="tools()"
      hint="Each answer of Claude counts for the tools whose results it reads, shared between them when it reads several. The answers to your own messages count apart."
    />
    @if (firstDay()) {
      <p class="note">
        {{
          'Projects, conversations and tools are counted since {date}.' | t: { date: firstDay() }
        }}
      </p>
    }
  `,
  styles: `
    :host {
      display: contents;
    }
    .note {
      margin: 0;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
  `,
})
export class TokenBreakdown {
  private readonly i18n = inject(I18nStore);
  private readonly projectsStore = inject(ProjectsStore);
  readonly history = input.required<TokenHistory>();
  /** The first day counted, as 2006-01-02; every day when empty. */
  readonly since = input.required<string>();

  private readonly labels = computed(() => this.history().labels ?? {});

  protected readonly projects = computed<ShareRow[]>(() =>
    sharesOf(this.history().projects ?? [], this.since()).map((share) => ({
      key: share.key,
      name: this.projectName(share.key),
      tooltip: share.key,
      total: share.total,
      apiCost: share.apiCost,
    })),
  );

  protected readonly conversations = computed<ShareRow[]>(() =>
    sharesOf(this.history().conversations ?? [], this.since()).map((share) => {
      const label = this.labels()[share.key];
      return {
        key: share.key,
        name: label?.title || this.i18n.t('Untitled conversation'),
        detail: label?.project ? this.projectName(label.project) : '',
        tooltip: label?.title || share.key,
        total: share.total,
        apiCost: share.apiCost,
      };
    }),
  );

  protected readonly tools = computed<ShareRow[]>(() =>
    sharesOf(this.history().tools ?? [], this.since()).map((share) => ({
      key: share.key,
      name: share.key === USER_MESSAGES_KEY ? this.i18n.t('Your messages') : toolName(share.key),
      tooltip: share.key === USER_MESSAGES_KEY ? '' : share.key,
      total: share.total,
      apiCost: share.apiCost,
      calls: share.calls,
    })),
  );

  /** The first day with shares, when the range starts before it. */
  protected readonly firstDay = computed(() => {
    const day = firstDayOf(this.history().projects ?? []);
    const first = day > this.since() ? day : '';
    return first
      ? new Intl.DateTimeFormat(this.i18n.language(), { dateStyle: 'medium' }).format(
          dateOfDay(first),
        )
      : '';
  });

  /** The name of the Overdrive project at a folder, or the folder's own. */
  private projectName(path: string): string {
    return (
      this.projectsStore.projects().find((project) => project.path === path)?.name ??
      folderName(path)
    );
  }
}

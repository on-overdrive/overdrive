import { Component, computed, inject, signal } from '@angular/core';
import type { BoardPullRequest } from '@backend/features/reviews';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { EmptyState } from '@shared/empty-state';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button';
import { forgeLook } from '@shared/review-states';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';
import { timeSince } from '@shared/time-since';
import { BoardColumnView } from './board-column';
import { attentionCount, boardColumns, type BoardSide } from './board-columns';
import { PullRequestBoardStore } from './pull-request-board-store';

/** Every project, in the project filter. */
const ALL_PROJECTS = '';

/** Every forge, in the forge filter. */
const ALL_FORGES = '';

/** The open pull requests of the user on GitHub, GitLab and Gitea, sorted in columns by what they need. */
import { OpenPullRequestDialog } from './open-pull-request-dialog';
import { ReviewDialog } from './review-dialog';

@Component({
  selector: 'app-pull-request-board',
  imports: [
    TranslatePipe,
    EmptyState,
    IconButton,
    SegmentedControl,
    SelectMenu,
    BoardColumnView,
    ReviewDialog,
    OpenPullRequestDialog,
  ],
  templateUrl: './pull-request-board.html',
  styleUrl: './pull-request-board.css',
})
export class PullRequestBoard {
  protected readonly store = inject(PullRequestBoardStore);
  protected readonly panels = inject(PanelsStore);
  private readonly projects = inject(ProjectsStore);
  private readonly i18n = inject(I18nStore);

  protected readonly side = signal<BoardSide>('toReview');
  protected readonly projectFilter = signal(ALL_PROJECTS);
  protected readonly forgeFilter = signal(ALL_FORGES);

  /** The forges the board was read from, offered as a filter when there are several. */
  protected readonly forgeOptions = computed(() => {
    const accounts = this.store.board()?.accounts ?? [];
    // Several accounts of a forge make one choice.
    const hosts = new Map(accounts.map((account) => [account.provider, account.host]));
    return [...hosts].map(([provider, host]) => ({
      provider,
      name: forgeLook(provider)?.name ?? host,
    }));
  });

  protected readonly forgeChoices = computed<SelectMenuOption<string>[]>(() => [
    { value: ALL_FORGES, label: this.i18n.t('Every forge') },
    ...this.forgeOptions().map((forge) => ({ value: forge.provider as string, label: forge.name })),
  ]);

  /** "me", or "me (GitHub), me-at-work (Gitea)" when several forges are read. */
  protected readonly accounts = computed(() => {
    const accounts = this.store.board()?.accounts ?? [];
    if (accounts.length === 1) {
      return accounts[0].login;
    }
    return accounts
      .map((account) => `${account.login} (${forgeLook(account.provider)?.name ?? account.host})`)
      .join(', ');
  });

  /** Projects that have pull requests on the board. */
  protected readonly projectOptions = computed(() => {
    const board = this.store.board();
    const identifiers = new Set(
      [...(board?.authored ?? []), ...(board?.toReview ?? [])].map((pull) => pull.projectId),
    );
    return this.projects.projects().filter((project) => identifiers.has(project.id));
  });

  protected readonly projectChoices = computed<SelectMenuOption<string>[]>(() => [
    { value: ALL_PROJECTS, label: this.i18n.t('Every project') },
    ...this.projectOptions().map((project) => ({ value: project.id, label: project.name })),
  ]);

  private readonly filtered = computed(() => {
    const board = this.store.board();
    const projectId = this.projectFilter();
    const forge = this.forgeFilter();
    const keep = (pulls: BoardPullRequest[]) =>
      pulls.filter(
        (pull) =>
          (projectId === ALL_PROJECTS || pull.projectId === projectId) &&
          (forge === ALL_FORGES || pull.repository.provider === forge),
      );
    return { authored: keep(board?.authored ?? []), toReview: keep(board?.toReview ?? []) };
  });

  protected readonly sideOptions = computed<SegmentOption<BoardSide>[]>(() => {
    const { authored, toReview } = this.filtered();
    return [
      { value: 'toReview', label: this.sideLabel('To review', 'toReview', toReview), icon: 'show' },
      { value: 'authored', label: this.sideLabel('Mine', 'authored', authored), icon: 'user' },
    ];
  });

  protected readonly columns = computed(() =>
    boardColumns(this.side(), this.filtered()[this.side()]),
  );

  protected readonly readAt = computed(() => {
    const readAt = this.store.readAt();
    return readAt ? timeSince(readAt, this.i18n.language()) : '';
  });

  /** "To review · 2/5": what waits for the user, out of all. */
  private sideLabel(label: string, side: BoardSide, pulls: BoardPullRequest[]): string {
    const waiting = attentionCount(side, pulls);
    const translated = this.i18n.t(label);
    return waiting > 0
      ? `${translated} · ${waiting}/${pulls.length}`
      : `${translated} · ${pulls.length}`;
  }
}

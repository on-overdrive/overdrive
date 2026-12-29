import { Component, computed, DestroyRef, inject, signal } from '@angular/core';
import {
  IssueTrackersStore,
  type TrackerIssueSummary,
} from '@core/integrations/issue-trackers-store';
import { readFailure } from '@core/runtime/failure';
import { AUTOMATIC_PROJECT } from '@core/workspace/selection-store';
import { Autofocus } from '@shared/autofocus';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { Icon } from '@shared/icon/icon';
import { SelectMenu } from '@shared/select-menu/select-menu';
import { FactoryStore } from '../factory-store';
import { IssueProjects } from '../issue-projects';
import { NewTasks } from '../new-tasks';
import { ReadyIssuesStore } from '../ready-issues-store';

const SEARCH_DELAY_MILLISECONDS = 250;

/**
 * The issues of the user ready to start, the most urgent first, else those a
 * search finds. A click on one starts a task on it in the workflow on screen,
 * or shows the task already about it.
 */
@Component({
  selector: 'app-ready-issues',
  imports: [Autofocus, DialogFrame, Icon, IconButton, SelectMenu, TranslatePipe],
  templateUrl: './ready-issues.html',
  styleUrl: './ready-issues.css',
})
export class ReadyIssues {
  protected readonly ready = inject(ReadyIssuesStore);
  private readonly trackers = inject(IssueTrackersStore);
  private readonly factory = inject(FactoryStore);
  protected readonly newTasks = inject(NewTasks);
  protected readonly projects = inject(IssueProjects);
  private readonly i18n = inject(I18nStore);

  protected readonly trackerName = computed(() => {
    const tracker = this.ready.tracker();
    return tracker ? this.trackers.nameOf(tracker) : '';
  });
  protected readonly automaticProject = AUTOMATIC_PROJECT;
  protected readonly projectOptions = computed(() => [
    { value: AUTOMATIC_PROJECT, label: this.i18n.t('Auto') },
    ...this.newTasks.projects().map((project) => ({ value: project.id, label: project.name })),
  ]);
  protected readonly query = signal('');
  /** What the search found; undefined without one. */
  private readonly found = signal<TrackerIssueSummary[] | undefined>(undefined);
  private readonly searching = signal(false);
  private readonly searchFailure = signal('');
  private searchTimer?: ReturnType<typeof setTimeout>;
  /** Counts the searches, so a slow answer never replaces a newer one. */
  private searches = 0;
  /** The key of the issue whose task is being created. */
  protected readonly starting = signal('');

  protected readonly rows = computed(() =>
    (this.query() ? (this.found() ?? []) : this.ready.issues()).map((issue) => ({
      issue,
      task: this.ready.taskOf(issue),
      facts: [issue.type, issue.priority, issue.status].filter(Boolean).join(' · '),
    })),
  );
  protected readonly loading = computed(() =>
    this.query() ? this.searching() : this.ready.loading(),
  );
  protected readonly failure = computed(() =>
    this.query() ? this.searchFailure() : this.ready.failure(),
  );

  constructor() {
    inject(DestroyRef).onDestroy(() => clearTimeout(this.searchTimer));
  }

  /** Stays until the task being created shows. */
  protected close(): void {
    if (!this.starting()) {
      this.ready.offered.set(false);
    }
  }

  protected refresh(): void {
    if (this.query()) {
      void this.run(this.query());
    } else {
      void this.ready.refresh();
    }
  }

  protected search(text: string): void {
    const query = text.trim();
    this.query.set(query);
    this.searches++;
    this.found.set(undefined);
    this.searchFailure.set('');
    this.searching.set(query !== '');
    clearTimeout(this.searchTimer);
    if (query) {
      this.searchTimer = setTimeout(() => void this.run(query), SEARCH_DELAY_MILLISECONDS);
    }
  }

  protected async choose(issue: TrackerIssueSummary): Promise<void> {
    const task = this.ready.taskOf(issue);
    if (task) {
      this.factory.showTask(task);
      this.close();
      return;
    }
    if (this.starting()) {
      return;
    }
    this.starting.set(issue.key);
    const started = await this.newTasks.startIssue(this.projects.chosen(), issue);
    this.starting.set('');
    if (started) {
      this.close();
    }
  }

  /** Opens the form of a new task instead, to write it or to choose its branch and agent. */
  protected writeTask(): void {
    this.close();
    this.newTasks.start(
      this.projects.chosen()?.id ?? AUTOMATIC_PROJECT,
      this.newTasks.inputStage(),
    );
  }

  private async run(query: string): Promise<void> {
    const tracker = this.ready.tracker();
    if (!tracker) {
      return;
    }
    const search = ++this.searches;
    this.searching.set(true);
    this.searchFailure.set('');
    try {
      const found = await this.trackers.search(tracker, query);
      if (search === this.searches) {
        this.found.set(found);
      }
    } catch (error) {
      if (search === this.searches) {
        this.searchFailure.set(readFailure(error).message);
      }
    } finally {
      if (search === this.searches) {
        this.searching.set(false);
      }
    }
  }
}

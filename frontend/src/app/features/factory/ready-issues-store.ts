import { computed, inject, Injectable, signal } from '@angular/core';
import {
  IssueTrackersStore,
  type IssueTracker,
  type TrackerIssueSummary,
} from '@core/integrations/issue-trackers-store';
import { readFailure } from '@core/runtime/failure';
import { FactoryStore } from './factory-store';
import type { FactoryTask } from './factory-task';
import { inputOf, trackerOfSource } from './workflow-input';

/** The issues of the user ready to start, in the tracker the workflow on screen takes them from. */
@Injectable({ providedIn: 'root' })
export class ReadyIssuesStore {
  private readonly trackers = inject(IssueTrackersStore);
  private readonly factory = inject(FactoryStore);

  /** The connected tracker of the workflow; undefined when tasks are written by hand. */
  readonly tracker = computed(() => {
    const workflow = this.factory.workflow();
    const chosen = workflow && trackerOfSource(inputOf(workflow).source);
    return this.trackers.trackers().find((tracker) => tracker === chosen);
  });
  private readonly read = signal<{ tracker: IssueTracker; issues: TrackerIssueSummary[] }>({
    tracker: 'jira',
    issues: [],
  });
  /** Those of the other tracker never show while this one is read. */
  readonly issues = computed(() => {
    const { tracker, issues } = this.read();
    return tracker === this.tracker() ? issues : [];
  });
  /** Those no task of the factory is about. */
  readonly waiting = computed(() => this.issues().filter((issue) => !this.taskOf(issue)));
  readonly loading = signal(false);
  readonly failure = signal('');
  /** Whether the dialog that offers them shows. */
  readonly offered = signal(false);
  /** Counts the readings, so a slow answer never replaces a newer one. */
  private readings = 0;

  /** The task already about an issue: its title starts with the key. */
  taskOf({ key }: TrackerIssueSummary): FactoryTask | undefined {
    return this.factory
      .tasks()
      .find(({ task }) => task.title === key || task.title.startsWith(key + ' '));
  }

  offer(): void {
    this.offered.set(true);
    void this.refresh();
  }

  async refresh(): Promise<void> {
    const reading = ++this.readings;
    const tracker = this.tracker();
    this.failure.set('');
    this.loading.set(tracker !== undefined);
    if (!tracker) {
      return;
    }
    try {
      const issues = await this.trackers.ready(tracker);
      if (reading === this.readings) {
        this.read.set({ tracker, issues });
      }
    } catch (error) {
      if (reading === this.readings) {
        this.failure.set(readFailure(error).message);
      }
    } finally {
      if (reading === this.readings) {
        this.loading.set(false);
      }
    }
  }
}

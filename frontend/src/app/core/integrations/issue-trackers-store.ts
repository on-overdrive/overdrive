import { Injectable, computed, inject } from '@angular/core';
import type { Issue, IssueSummary } from '@backend/features/jira';
import { readFailure } from '@core/runtime/failure';
import { JiraStore } from './jira-store';
import { LinearStore } from './linear-store';

/** An issue tracker tasks can start from. */
export type IssueTracker = 'jira' | 'linear';

/** An issue of any tracker; they all read alike. */
export type TrackerIssue = Issue;
export type TrackerIssueSummary = IssueSummary;

const TRACKER_NAMES: Record<IssueTracker, string> = { jira: 'Jira', linear: 'Linear' };

/**
 * The connected issue trackers, Jira and Linear, behind one door: it finds
 * which one holds an issue key, reads the issue there and opens it.
 */
@Injectable({ providedIn: 'root' })
export class IssueTrackersStore {
  private readonly jira = inject(JiraStore);
  private readonly linear = inject(LinearStore);

  /** The connected trackers, Jira first. */
  readonly trackers = computed<IssueTracker[]>(() => [
    ...(this.jira.connected() ? (['jira'] as const) : []),
    ...(this.linear.connected() ? (['linear'] as const) : []),
  ]);
  readonly connected = computed(() => this.trackers().length > 0);

  /** The name of a tracker, such as "Linear". */
  nameOf(tracker: IssueTracker): string {
    return TRACKER_NAMES[tracker];
  }

  /**
   * The tracker holding a key: Linear for the keys of its teams, otherwise
   * Jira when it is connected, otherwise Linear.
   */
  trackerOf(key: string): IssueTracker | undefined {
    if (this.linear.connected() && this.linear.handles(key)) {
      return 'linear';
    }
    return this.trackers()[0];
  }

  /** Reads an issue from its tracker, trying Linear when Jira does not know it. */
  async issue(key: string): Promise<TrackerIssue> {
    const tracker = this.trackerOf(key);
    if (tracker === 'linear') {
      return this.linear.issue(key);
    }
    try {
      return await this.jira.issue(key);
    } catch (error) {
      if (this.linear.connected() && readFailure(error).kind === 'notFound') {
        return this.linear.issue(key);
      }
      throw error;
    }
  }

  /** The issues of the user that wait to be started in a tracker, the most urgent first. */
  ready(tracker: IssueTracker): Promise<TrackerIssueSummary[]> {
    return tracker === 'linear' ? this.linear.ready() : this.jira.ready();
  }

  /** The user's open issues of a tracker for an empty query, else the matching ones. */
  search(tracker: IssueTracker, query: string): Promise<TrackerIssueSummary[]> {
    return tracker === 'linear' ? this.linear.search(query) : this.jira.search(query);
  }

  /** The address of an issue in its tracker. */
  issueUrl(key: string): string {
    return this.trackerOf(key) === 'linear' ? this.linear.issueUrl(key) : this.jira.issueUrl(key);
  }
}

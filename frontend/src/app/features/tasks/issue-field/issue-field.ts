import { Component, effect, inject, input, model, output, signal } from '@angular/core';
import {
  IssueTrackersStore,
  type IssueTracker,
  type TrackerIssue,
  type TrackerIssueSummary,
} from '@core/integrations/issue-trackers-store';
import { readFailure } from '@core/runtime/failure';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { issueKeyIn } from '../branch-naming';
import { IssuePicker } from '../issue-picker/issue-picker';

/** Pause after the last key stroke before the issue is looked up in its tracker. */
const LOOKUP_DELAY_MILLISECONDS = 400;

/** Who an issue is assigned to, when it is someone else than the user. */
export function takenBy(issue: TrackerIssue | undefined): string {
  return issue && !issue.assignedToMe ? issue.assignee : '';
}

/**
 * The optional tracker issue of a new task: a key or a link, typed or picked
 * from a search of a connected tracker, Jira or Linear. The issue is then read
 * from its tracker, and its summary offered as the title of the task.
 */
@Component({
  selector: 'app-issue-field',
  imports: [TranslatePipe, Icon, IssuePicker],
  templateUrl: './issue-field.html',
  styleUrl: './issue-field.css',
})
export class IssueField {
  /** The key of the issue, empty without one. */
  readonly key = model('');
  /** The link the key came from, if it was pasted as one. */
  readonly link = model('');
  /** The issue read from its tracker, once it is. */
  readonly issue = model<TrackerIssue | undefined>(undefined);
  /** The tracker whose issues show at once, to pick one. */
  readonly offeredTracker = input<IssueTracker>();
  /** The summary of an issue found or picked, to name the task after it. */
  readonly summaryFound = output<string>();

  protected readonly trackers = inject(IssueTrackersStore);
  protected readonly text = signal('');
  protected readonly failure = signal('');
  protected readonly takenBy = takenBy;

  constructor() {
    effect((onCleanup) => {
      const key = this.key();
      this.issue.set(undefined);
      this.failure.set('');
      if (key && this.trackers.connected()) {
        const timer = setTimeout(() => void this.lookUp(key), LOOKUP_DELAY_MILLISECONDS);
        onCleanup(() => clearTimeout(timer));
      }
    });
  }

  /** Shows an issue found elsewhere, such as a link pasted in the title. */
  fill(key: string, link = ''): void {
    this.text.set(link || key);
    this.key.set(key);
    this.link.set(link);
  }

  /** The issue, once its tracker answered: a task may be created before it did. */
  async settled(): Promise<TrackerIssue | undefined> {
    const key = this.key();
    if (key && this.trackers.connected() && !this.issue() && !this.failure()) {
      await this.lookUp(key);
    }
    return this.issue();
  }

  /** The name of the tracker the key belongs to, such as "Linear". */
  protected trackerName(): string {
    const tracker = this.trackers.trackerOf(this.key());
    return tracker ? this.trackers.nameOf(tracker) : '';
  }

  protected change(text: string): void {
    this.text.set(text);
    const found = issueKeyIn(text);
    this.key.set(found?.key ?? '');
    this.link.set(found?.link ?? '');
  }

  protected pick(issue: TrackerIssueSummary): void {
    this.fill(issue.key);
    this.summaryFound.emit(issue.summary);
  }

  private async lookUp(key: string): Promise<void> {
    try {
      const issue = await this.trackers.issue(key);
      if (this.key() === key) {
        this.issue.set(issue);
        this.summaryFound.emit(issue.summary);
      }
    } catch (error) {
      if (this.key() === key) {
        this.failure.set(readFailure(error).message);
      }
    }
  }
}

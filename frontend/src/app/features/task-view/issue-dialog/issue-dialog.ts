import { Component, effect, inject, input, output, signal } from '@angular/core';
import { IssueTrackersStore, type TrackerIssue } from '@core/integrations/issue-trackers-store';
import { readFailure } from '@core/runtime/failure';
import { MarkdownText } from '@features/chat/markdown-text/markdown-text';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { openExternalUrl } from '@core/runtime/external-link';

/** A tracker issue read in place: its facts, its description and its comments. */
@Component({
  selector: 'app-issue-dialog',
  imports: [DialogFrame, MarkdownText, TranslatePipe],
  templateUrl: './issue-dialog.html',
  styleUrl: './issue-dialog.css',
})
export class IssueDialog {
  readonly key = input.required<string>();
  readonly closed = output<void>();
  private readonly trackers = inject(IssueTrackersStore);
  private readonly i18n = inject(I18nStore);

  protected readonly issue = signal<TrackerIssue | undefined>(undefined);
  protected readonly failure = signal('');

  constructor() {
    effect(() => {
      const key = this.key();
      this.issue.set(undefined);
      this.failure.set('');
      this.trackers
        .issue(key)
        .then((issue) => key === this.key() && this.issue.set(issue))
        .catch((error) => key === this.key() && this.failure.set(readFailure(error).message));
    });
  }

  protected trackerName(): string {
    const tracker = this.trackers.trackerOf(this.key());
    return tracker ? this.trackers.nameOf(tracker) : '';
  }

  /** The address the issue gave, else the one of the tracker holding its key. */
  protected openInTracker(): void {
    void openExternalUrl(this.issue()?.url || this.trackers.issueUrl(this.key()));
  }

  /** Jira writes the offset as +0100, which dates read only as +01:00; Linear writes UTC. */
  protected momentOf(created: string): string {
    const date = new Date(created.replace(/([+-]\d{2})(\d{2})$/, '$1:$2'));
    if (Number.isNaN(date.getTime())) {
      return created;
    }
    return date.toLocaleString(this.i18n.language(), { dateStyle: 'medium', timeStyle: 'short' });
  }
}

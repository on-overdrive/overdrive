import { Component, effect, inject, model, output, signal } from '@angular/core';
import type { Issue, IssueSummary } from '@backend/features/jira';
import { JiraStore } from '@core/integrations/jira-store';
import { readFailure } from '@core/runtime/failure';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { issueKeyIn } from './branch-naming';
import { JiraIssuePicker } from './jira-issue-picker';

/** Pause after the last key stroke before the issue is looked up in Jira. */
const LOOKUP_DELAY_MILLISECONDS = 400;

/**
 * The optional Jira issue of a new task: a key or a link, typed or picked
 * from a search when Jira is connected. The issue is then read from Jira, and
 * its summary offered as the title of the task.
 */
@Component({
  selector: 'app-jira-issue-field',
  imports: [TranslatePipe, JiraIssuePicker],
  templateUrl: './jira-issue-field.html',
  styleUrl: './jira-issue-field.css',
})
export class JiraIssueField {
  /** The key of the issue, empty without one. */
  readonly key = model('');
  /** The link the key came from, if it was pasted as one. */
  readonly link = model('');
  /** The issue read from Jira, once it is. */
  readonly issue = model<Issue | undefined>(undefined);
  /** The summary of an issue found or picked, to name the task after it. */
  readonly summaryFound = output<string>();

  protected readonly jira = inject(JiraStore);
  protected readonly text = signal('');
  protected readonly failure = signal('');

  constructor() {
    effect((onCleanup) => {
      const key = this.key();
      this.issue.set(undefined);
      this.failure.set('');
      if (key && this.jira.connected()) {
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

  protected change(text: string): void {
    this.text.set(text);
    const found = issueKeyIn(text);
    this.key.set(found?.key ?? '');
    this.link.set(found?.link ?? '');
  }

  protected pick(issue: IssueSummary): void {
    this.fill(issue.key);
    this.summaryFound.emit(issue.summary);
  }

  private async lookUp(key: string): Promise<void> {
    try {
      const issue = await this.jira.issue(key);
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

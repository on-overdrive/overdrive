import { Component, effect, inject, input, output, signal } from '@angular/core';
import { Browser } from '@wailsio/runtime';
import { IssueTrackersStore, type TrackerIssue } from '@core/integrations/issue-trackers-store';
import { readFailure } from '@core/runtime/failure';
import { DialogFrame } from '@shared/dialog-frame';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** A tracker issue read in place: its facts, its description and its comments. */
@Component({
  selector: 'app-issue-dialog',
  imports: [DialogFrame, TranslatePipe],
  template: `
    <app-dialog-frame [title]="key()" [width]="720" (closed)="closed.emit()">
      @if (issue(); as issue) {
        <h3>{{ issue.summary }}</h3>
        <div class="facts">
          @if (issue.status) {
            <span class="status" [attr.data-category]="issue.statusCategory">{{
              issue.status
            }}</span>
          }
          @for (fact of [issue.type, issue.priority]; track $index) {
            @if (fact) {
              <span class="fact">{{ fact }}</span>
            }
          }
          <span class="fact">{{ issue.assignee || ('Unassigned' | t) }}</span>
          @for (label of issue.labels ?? []; track label) {
            <span class="label">{{ label }}</span>
          }
        </div>

        <section>
          <h4>{{ 'Description' | t }}</h4>
          @if (issue.description.trim()) {
            <p class="text">{{ issue.description.trim() }}</p>
          } @else {
            <p class="muted">{{ 'No description' | t }}</p>
          }
        </section>

        <section>
          <h4>{{ 'Comments' | t }} ({{ (issue.comments ?? []).length }})</h4>
          @for (comment of issue.comments ?? []; track $index) {
            <article class="comment">
              <header>
                <strong>{{ comment.author }}</strong>
                <span class="muted">{{ momentOf(comment.created) }}</span>
              </header>
              <p class="text">{{ comment.body.trim() }}</p>
            </article>
          } @empty {
            <p class="muted">{{ 'No comments' | t }}</p>
          }
        </section>
      } @else if (failure()) {
        <p class="failure">{{ failure() }}</p>
      } @else {
        <p class="muted">{{ 'Loading {key}…' | t: { key: key() } }}</p>
      }

      <ng-container dialog-footer>
        <button type="button" class="button" (click)="closed.emit()">{{ 'Close' | t }}</button>
        <button type="button" class="button primary" (click)="openInTracker()">
          {{ 'Open in {tracker}' | t: { tracker: trackerName() } }}
        </button>
      </ng-container>
    </app-dialog-frame>
  `,
  styles: `
    h3 {
      margin: 0;
      color: var(--color-text-strong);
      font-size: var(--text-lg);
      font-weight: 600;
    }
    h4 {
      margin: 0 0 var(--space-3);
      color: var(--color-text-muted);
      font-size: var(--text-xs);
      font-weight: 600;
      text-transform: uppercase;
      letter-spacing: 0.04em;
    }
    p {
      margin: 0;
    }
    .facts {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-3);
      font-size: var(--text-xs);
    }
    .fact,
    .label,
    .status {
      padding: 0 var(--space-3);
      border-radius: var(--radius-sm);
      background: var(--color-hover);
      color: var(--color-text);
      line-height: 20px;
    }
    .label {
      font-family: var(--font-mono);
    }
    .status {
      font-weight: 600;
    }
    .status[data-category='indeterminate'] {
      background: var(--color-accent-soft);
      color: var(--color-accent);
    }
    .status[data-category='done'] {
      background: color-mix(in srgb, var(--color-success) 18%, transparent);
      color: var(--color-success);
    }
    .text {
      color: var(--color-text);
      font-size: var(--text-sm);
      line-height: 1.5;
      white-space: pre-wrap;
      overflow-wrap: anywhere;
    }
    .muted {
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    .comment {
      padding: var(--space-4) 0;
      border-top: 1px solid var(--color-border);
    }
    .comment header {
      display: flex;
      align-items: baseline;
      gap: var(--space-4);
      margin-bottom: var(--space-2);
      font-size: var(--text-sm);
    }
    .failure {
      color: var(--color-danger);
      font-size: var(--text-sm);
    }
  `,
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
    void Browser.OpenURL(this.issue()?.url || this.trackers.issueUrl(this.key()));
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

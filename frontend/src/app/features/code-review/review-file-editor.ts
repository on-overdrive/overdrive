import { Component, computed, inject } from '@angular/core';
import { EmptyState } from '@shared/empty-state';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { I18nStore } from '@shared/i18n/i18n-store';
import { MergeEditor, type ChosenLines, type LineAnnotation } from '@shared/merge-editor';
import { ReviewCommentsStore } from './review-comments-store';
import { ReviewFilesStore } from './review-files-store';
import { SEVERITY_LABELS } from './review-looks';
import { ReviewTriageStore } from './review-triage-store';

/** The selected file side by side, editable on the right, with its notes. */
@Component({
  selector: 'app-review-file-editor',
  imports: [TranslatePipe, MergeEditor, EmptyState],
  template: `
    @if (files.selectedChange(); as change) {
      <header>
        <span class="path monospace" [title]="change.path">{{ change.path }}</span>
        @if (files.dirty()) {
          <span class="unsaved">{{ 'Unsaved' | t }}</span>
          <button type="button" class="button" (click)="files.discard()">
            {{ 'Discard' | t }}
          </button>
          <button
            type="button"
            class="button primary"
            [disabled]="files.saving()"
            (click)="files.save()"
          >
            {{ 'Save' | t }}
          </button>
        } @else {
          <span class="hint">{{ 'Click a line number to comment' | t }}</span>
        }
      </header>
      @if (files.changedOnDisk()) {
        <p class="warning">
          {{ 'The file changed on disk while you edited it.' | t }}
          <button type="button" class="link" (click)="files.discard()">
            {{ 'Load the version on disk' | t }}
          </button>
        </p>
      }
      @if (files.error()) {
        <p class="warning">{{ files.error() }}</p>
      } @else if (change.binary || files.versions()?.unreadable) {
        <app-empty-state icon="file" title="This file cannot be shown as text" />
      } @else if (files.versions(); as versions) {
        @for (path of [change.path]; track path) {
          <app-merge-editor
            [path]="path"
            [base]="versions.base"
            [current]="files.current()"
            [annotations]="annotations()"
            [revealed]="files.revealed()"
            (currentChange)="files.edit($event)"
            (linesChosen)="comment(path, $event)"
            (saveRequested)="files.save()"
          />
        }
      }
    } @else {
      <app-empty-state
        icon="diff"
        title="Pick a file to review"
        description="The base is on the left, the worktree on the right: edit it, or click a line number to comment."
      />
    }
  `,
  styleUrl: './review-file-editor.css',
})
export class ReviewFileEditor {
  protected readonly files = inject(ReviewFilesStore);
  private readonly comments = inject(ReviewCommentsStore);
  private readonly triage = inject(ReviewTriageStore);
  private readonly i18n = inject(I18nStore);

  protected readonly annotations = computed<LineAnnotation[]>(() => {
    const path = this.files.selectedPath();
    const comments = this.comments
      .comments()
      .filter((comment) => comment.path === path)
      .map((comment) => ({
        side: comment.side,
        line: comment.end,
        label: this.i18n.t('You'),
        text: comment.text,
        tone: 'comment',
      }));
    const findings = this.triage.findingsOf(path).map((finding) => ({
      side: 'current' as const,
      line: finding.line,
      label: this.i18n.t(SEVERITY_LABELS[finding.severity] ?? 'Question'),
      text: finding.title,
      tone: finding.severity,
    }));
    return [...comments, ...findings];
  });

  protected comment(path: string, lines: ChosenLines): void {
    this.comments.startDraft(path, lines);
  }
}

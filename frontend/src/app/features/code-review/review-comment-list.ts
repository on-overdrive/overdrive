import { Component, inject } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button';
import { CommentComposer } from './comment-composer';
import { ReviewCommentsStore } from './review-comments-store';
import { ReviewFilesStore } from './review-files-store';
import type { ReviewComment } from './review-message';

/** The comments waiting to be sent, with the composer of the next one. */
@Component({
  selector: 'app-review-comment-list',
  imports: [TranslatePipe, IconButton, CommentComposer],
  template: `
    <app-comment-composer />
    <div class="comments">
      @for (comment of store.comments(); track comment.identifier) {
        <article>
          <button type="button" class="location monospace" (click)="visit(comment)">
            {{ comment.path }}{{ comment.start > 0 ? ':' + comment.start : '' }}
          </button>
          <p>{{ comment.text }}</p>
          <app-icon-button
            icon="trash"
            label="Remove the comment"
            [size]="14"
            tone="danger"
            (pressed)="store.remove(comment.identifier)"
          />
        </article>
      } @empty {
        @if (!store.draft()) {
          <p class="note">{{ 'Click a line number in the editor to comment on it.' | t }}</p>
        }
      }
    </div>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-height: 0;
    }
    .comments {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-2);
      padding: var(--space-3);
      overflow: auto;
    }
    article {
      display: grid;
      grid-template-columns: 1fr auto;
      gap: var(--space-1);
      padding: var(--space-2);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
    }
    .location {
      overflow: hidden;
      padding: 0;
      border: none;
      background: none;
      color: var(--color-accent);
      font-size: var(--text-xs);
      text-align: start;
      text-overflow: ellipsis;
      white-space: nowrap;
      cursor: pointer;
    }
    p {
      grid-column: 1;
      margin: 0;
      color: var(--color-text);
      font-size: var(--text-sm);
      white-space: pre-wrap;
    }
    app-icon-button {
      grid-row: 1 / span 2;
      grid-column: 2;
    }
    .note {
      color: var(--color-text-subtle);
    }
  `,
})
export class ReviewCommentList {
  protected readonly store = inject(ReviewCommentsStore);
  private readonly files = inject(ReviewFilesStore);

  protected visit(comment: ReviewComment): void {
    this.files.reveal(comment.path, comment.side, comment.start);
  }
}

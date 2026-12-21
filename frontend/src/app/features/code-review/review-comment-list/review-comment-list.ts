import { Component, inject } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { ReviewCommentsStore } from '../review-comments-store';
import { ReviewFilesStore } from '../review-files-store';
import type { ReviewComment } from '../review-message';

/** The comments waiting to be sent; they are written under their lines. */
@Component({
  selector: 'app-review-comment-list',
  imports: [TranslatePipe, IconButton],
  templateUrl: './review-comment-list.html',
  styleUrl: './review-comment-list.css',
})
export class ReviewCommentList {
  protected readonly store = inject(ReviewCommentsStore);
  private readonly files = inject(ReviewFilesStore);

  protected visit(comment: ReviewComment): void {
    this.files.reveal(comment.path, comment.side, comment.start);
  }
}

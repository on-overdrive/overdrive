import { Component, computed, inject } from '@angular/core';
import { Importance } from '@backend/features/codereview';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ReviewCommentsStore } from './review-comments-store';
import { ReviewFilesStore } from './review-files-store';
import { IMPORTANCE_LOOKS } from './review-looks';
import { orderForReview } from './review-order';
import { ReviewTriageStore } from './review-triage-store';
import { ReviewViewedStore } from './review-viewed-store';

/** The changed files, the ones to read first on top once triaged. */
@Component({
  selector: 'app-review-file-list',
  imports: [TranslatePipe, Icon],
  template: `
    @for (file of files(); track file.change.path) {
      <button
        type="button"
        class="file"
        [class.selected]="file.change.path === store.selectedPath()"
        [class.skimmable]="file.assessment?.importance === trivial"
        [class.viewed]="viewed.viewedPaths().has(file.change.path)"
        [title]="file.assessment?.reason || file.change.path"
        (click)="store.select(file.change.path)"
      >
        <span class="name">
          @if (viewed.viewedPaths().has(file.change.path)) {
            <app-icon
              class="viewed-mark"
              name="check"
              [size]="11"
              [attr.aria-label]="'Viewed' | t"
            />
          }
          {{ nameOf(file.change.path) }}
          @if (store.isDirty(file.change.path)) {
            <span class="unsaved" [attr.aria-label]="'Unsaved' | t">●</span>
          }
        </span>
        <span class="directory">{{ directoryOf(file.change.path) }}</span>
        <span class="details">
          @if (file.assessment; as assessment) {
            <span class="importance" [attr.data-tone]="looks[assessment.importance].tone">
              {{ looks[assessment.importance].label | t }}
            </span>
          }
          @if (commentCounts().get(file.change.path); as count) {
            <span class="comments"><app-icon name="comment" [size]="11" /> {{ count }}</span>
          }
          <span class="additions">+{{ file.change.additions }}</span>
          <span class="deletions">−{{ file.change.deletions }}</span>
        </span>
      </button>
    } @empty {
      <p class="note">{{ 'No change yet' | t }}</p>
    }
  `,
  styleUrl: './review-file-list.css',
})
export class ReviewFileList {
  protected readonly store = inject(ReviewFilesStore);
  private readonly changes = inject(WorktreeChangesStore);
  private readonly triage = inject(ReviewTriageStore);
  private readonly comments = inject(ReviewCommentsStore);
  protected readonly viewed = inject(ReviewViewedStore);
  protected readonly looks = IMPORTANCE_LOOKS;
  protected readonly trivial = Importance.ImportanceTrivial;

  protected readonly files = computed(() =>
    orderForReview(this.changes.againstBase(), this.triage.triage()),
  );
  protected readonly commentCounts = computed(() => {
    const counts = new Map<string, number>();
    for (const comment of this.comments.comments()) {
      counts.set(comment.path, (counts.get(comment.path) ?? 0) + 1);
    }
    return counts;
  });

  protected nameOf(path: string): string {
    return path.split('/').pop() ?? path;
  }

  protected directoryOf(path: string): string {
    return path.includes('/') ? path.slice(0, path.lastIndexOf('/')) : '';
  }
}

import { Component, computed, inject, signal } from '@angular/core';
import type { FileChange } from '@backend/domain';
import { changeRows } from '@shared/diff/change-tree';
import { ChangeTreePreference, toggledFolder } from '@shared/diff/change-tree-preference';
import { Importance } from '@backend/features/codereview';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { NgTemplateOutlet } from '@angular/common';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ReviewCommentsStore } from '../review-comments-store';
import { ReviewFilesStore } from '../review-files-store';
import { IMPORTANCE_LOOKS } from '../review-looks';
import { orderForReview } from '../review-order';
import { ReviewTriageStore } from '../review-triage-store';
import { ReviewViewedStore } from '../review-viewed-store';

/** The changed files, the ones to read first on top once triaged. */
@Component({
  selector: 'app-review-file-list',
  imports: [TranslatePipe, Icon, NgTemplateOutlet],
  templateUrl: './review-file-list.html',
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
  protected readonly preference = inject(ChangeTreePreference);
  /** The assessment of each file by the triage, by path. */
  protected readonly assessments = computed(
    () => new Map(this.files().map((file) => [file.change.path, file.assessment])),
  );
  readonly collapsedFolders = signal<ReadonlySet<string>>(new Set());
  protected readonly rows = computed(() =>
    changeRows(this.changes.againstBase(), this.collapsedFolders()),
  );
  /** Every folder of the tree, open or not. */
  readonly folderPaths = computed(() =>
    changeRows(this.changes.againstBase(), new Set()).flatMap((row) =>
      row.kind === 'folder' ? [row.path] : [],
    ),
  );
  readonly allFoldersCollapsed = computed(() => {
    const collapsed = this.collapsedFolders();
    return this.folderPaths().every((path) => collapsed.has(path));
  });

  toggleAllFolders(): void {
    this.collapsedFolders.set(this.allFoldersCollapsed() ? new Set() : new Set(this.folderPaths()));
  }

  protected toggleFolder(path: string): void {
    this.collapsedFolders.set(toggledFolder(this.collapsedFolders(), path));
  }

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

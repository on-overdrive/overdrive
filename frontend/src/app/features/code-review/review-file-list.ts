import { Component, computed, inject, signal } from '@angular/core';
import type { FileChange } from '@backend/domain';
import { changeRows } from '@shared/diff/change-tree';
import { ChangeTreePreference, toggledFolder } from '@shared/diff/change-tree-preference';
import { Importance } from '@backend/features/codereview';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { NgTemplateOutlet } from '@angular/common';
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
  imports: [TranslatePipe, Icon, NgTemplateOutlet],
  template: `
    @if (preference.tree()) {
      @for (row of rows(); track row.kind === 'folder' ? 'folder:' + row.path : row.change.path) {
        @if (row.kind === 'folder') {
          <button
            type="button"
            class="folder"
            [style.padding-inline-start.px]="8 + row.depth * 12"
            [attr.aria-expanded]="!collapsedFolders().has(row.path)"
            [title]="row.path"
            (click)="toggleFolder(row.path)"
          >
            <app-icon
              [name]="collapsedFolders().has(row.path) ? 'chevronRight' : 'chevronDown'"
              [size]="11"
            />
            <app-icon
              [name]="collapsedFolders().has(row.path) ? 'folder' : 'folderOpen'"
              [size]="13"
            />
            <span class="folder-name">{{ row.name }}</span>
          </button>
        } @else {
          <ng-container
            *ngTemplateOutlet="
              fileRow;
              context: { $implicit: row.change, depth: row.depth, tree: true }
            "
          />
        }
      } @empty {
        <p class="note">{{ 'No change yet' | t }}</p>
      }
    } @else {
      @for (file of files(); track file.change.path) {
        <ng-container
          *ngTemplateOutlet="fileRow; context: { $implicit: file.change, depth: 0, tree: false }"
        />
      } @empty {
        <p class="note">{{ 'No change yet' | t }}</p>
      }
    }

    <ng-template #fileRow let-change let-depth="depth" let-tree="tree">
      @let assessment = assessments().get(change.path);
      <button
        type="button"
        class="file"
        [class.in-tree]="tree"
        [style.padding-inline-start.px]="tree ? 8 + depth * 12 + 17 : null"
        [class.selected]="change.path === store.selectedPath()"
        [class.skimmable]="assessment?.importance === trivial"
        [class.viewed]="viewed.viewedPaths().has(change.path)"
        [title]="assessment?.reason || change.path"
        (click)="store.select(change.path)"
      >
        <span class="name">
          @if (viewed.viewedPaths().has(change.path)) {
            <app-icon
              class="viewed-mark"
              name="check"
              [size]="11"
              [attr.aria-label]="'Viewed' | t"
            />
          }
          {{ nameOf(change.path) }}
          @if (store.isDirty(change.path)) {
            <span class="unsaved" [attr.aria-label]="'Unsaved' | t">●</span>
          }
        </span>
        @if (!tree) {
          <span class="directory">{{ directoryOf(change.path) }}</span>
        }
        <span class="details">
          @if (assessment) {
            <span class="importance" [attr.data-tone]="looks[assessment.importance].tone">
              {{ looks[assessment.importance].label | t }}
            </span>
          }
          @if (commentCounts().get(change.path); as count) {
            <span class="comments"><app-icon name="comment" [size]="11" /> {{ count }}</span>
          }
          <span class="additions">+{{ change.additions }}</span>
          <span class="deletions">−{{ change.deletions }}</span>
        </span>
      </button>
    </ng-template>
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

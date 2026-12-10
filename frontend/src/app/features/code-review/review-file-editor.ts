import { Component, ElementRef, computed, effect, inject, untracked } from '@angular/core';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { EmptyState } from '@shared/empty-state';
import { ReviewFileSection } from './review-file-section';
import { ReviewFilesStore } from './review-files-store';
import { orderForReview } from './review-order';
import { ReviewTriageStore } from './review-triage-store';
import { ReviewViewedStore } from './review-viewed-store';

/** The selected file side by side, or every file one under the other. */
@Component({
  selector: 'app-review-file-editor',
  imports: [ReviewFileSection, EmptyState],
  host: { '[class.continuous]': "files.layout() === 'continuous'" },
  template: `
    @if (files.layout() === 'continuous') {
      @for (path of orderedPaths(); track path) {
        <app-review-file-section [path]="path" [continuous]="true" />
      }
    } @else if (files.selectedChange()) {
      @for (path of [files.selectedPath()]; track path) {
        <app-review-file-section [path]="path" (viewedChange)="showNextAfter(path, $event)" />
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
  private readonly changes = inject(WorktreeChangesStore);
  private readonly triage = inject(ReviewTriageStore);
  private readonly viewed = inject(ReviewViewedStore);

  protected readonly orderedPaths = computed(() =>
    orderForReview(this.changes.againstBase(), this.triage.triage()).map(
      (file) => file.change.path,
    ),
  );

  /** Once a file is marked as viewed, the next one not viewed yet shows. */
  protected showNextAfter(path: string, viewed: boolean): void {
    if (!viewed) {
      return;
    }
    const paths = this.orderedPaths();
    const start = paths.indexOf(path);
    const next = [...paths.slice(start + 1), ...paths.slice(0, start)].find(
      (candidate) => !this.viewed.isViewed(candidate),
    );
    if (next) {
      this.files.select(next);
    }
  }

  constructor() {
    const host = inject<ElementRef<HTMLElement>>(ElementRef).nativeElement;
    // In the continuous review, picking a file scrolls to it.
    effect(() => {
      const path = this.files.selectedPath();
      const revealed = this.files.revealed();
      if (untracked(this.files.layout) !== 'continuous' || !path || revealed) {
        return;
      }
      const section = [...host.querySelectorAll<HTMLElement>('app-review-file-section')].find(
        (candidate) => candidate.dataset['path'] === path,
      );
      if (section && !section.contains(document.activeElement)) {
        section.scrollIntoView({ block: 'start' });
      }
    });
  }
}

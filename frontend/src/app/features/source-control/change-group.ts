import { Component, computed, inject, input } from '@angular/core';
import type { FileChange } from '@backend/domain';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { DiffFile } from '@shared/diff/diff-file';
import type { ImageLoader } from '@shared/diff/image-preview';
import type { HunkActionKind } from '@shared/diff/hunk-action';
import { IconButton } from '@shared/icon-button';
import { SourceControlActions } from './source-control-actions';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The staged or the unstaged changes, with file and hunk actions. */
@Component({
  selector: 'app-change-group',
  imports: [TranslatePipe, DiffFile, IconButton],
  templateUrl: './change-group.html',
  styleUrl: './change-group.css',
})
export class ChangeGroup {
  readonly title = input.required<string>();
  readonly changes = input.required<FileChange[]>();
  readonly staged = input.required<boolean>();
  protected readonly actions = inject(SourceControlActions);
  private readonly worktreeChanges = inject(WorktreeChangesStore);
  protected readonly imageLoader = computed<ImageLoader>(() => {
    const staged = this.staged();
    return (change) => this.worktreeChanges.imageVersions(change, staged);
  });
  protected readonly paths = computed(() => this.changes().map((change) => change.path));
  protected readonly hunkActions = computed<HunkActionKind[]>(() =>
    this.staged() ? ['unstage'] : ['stage', 'discard'],
  );
}

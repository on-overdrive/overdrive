import { Component, effect, input, output, signal } from '@angular/core';
import type { FileChange } from '@backend/domain';
import { Service as DiffsService } from '@backend/features/diffs';
import type { CommitFile } from '@backend/features/sourcecontrol';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { DiffFile } from '@shared/diff/diff-file/diff-file';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const SHORT_HASH_LENGTH = 7;

/** The changes a commit made to one of its files, over the history. */
@Component({
  selector: 'app-commit-file-dialog',
  imports: [DialogFrame, DiffFile, TranslatePipe],
  templateUrl: './commit-file-dialog.html',
  styleUrl: './commit-file-dialog.css',
})
export class CommitFileDialog {
  readonly worktreePath = input.required<string>();
  readonly hash = input.required<string>();
  readonly file = input.required<CommitFile>();
  readonly closed = output<void>();

  protected readonly shortHashLength = SHORT_HASH_LENGTH;
  protected readonly changes = signal<FileChange[] | undefined>(undefined);
  protected readonly failure = signal('');

  constructor() {
    effect(() => void this.load(this.worktreePath(), this.hash(), this.file()));
  }

  private async load(worktreePath: string, hash: string, file: CommitFile): Promise<void> {
    this.changes.set(undefined);
    this.failure.set('');
    if (!inDesktopHost()) {
      return;
    }
    try {
      const changes = await DiffsService.OfCommit(worktreePath, hash, file.path, file.previousPath);
      this.changes.set(changes ?? []);
    } catch (error) {
      this.failure.set(readFailure(error).message);
    }
  }
}

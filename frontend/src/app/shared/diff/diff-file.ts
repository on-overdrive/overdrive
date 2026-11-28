import { Component, computed, input, output, signal } from '@angular/core';
import { FileChangeStatus, type FileChange } from '@backend/domain';
import { Icon } from '@shared/icon';
import { DiffHunk } from './diff-hunk';
import type { HunkAction, HunkActionKind } from './hunk-action';
import { TranslatePipe } from '../i18n/translate-pipe';

const STATUS_LETTERS: Record<string, string> = {
  [FileChangeStatus.FileChangeStatusAdded]: 'A',
  [FileChangeStatus.FileChangeStatusModified]: 'M',
  [FileChangeStatus.FileChangeStatusDeleted]: 'D',
  [FileChangeStatus.FileChangeStatusRenamed]: 'R',
  [FileChangeStatus.FileChangeStatusUntracked]: 'U',
};

/** The diff of one file, collapsible, with its hunks. */
@Component({
  selector: 'app-diff-file',
  imports: [TranslatePipe, Icon, DiffHunk],
  templateUrl: './diff-file.html',
  styleUrl: './diff-file.css',
})
export class DiffFile {
  readonly change = input.required<FileChange>();
  readonly hunkActions = input<HunkActionKind[]>([]);
  readonly startCollapsed = input(false);
  readonly hunkActed = output<HunkAction>();

  protected readonly collapsedByUser = signal<boolean | undefined>(undefined);
  protected readonly collapsed = computed(() => this.collapsedByUser() ?? this.startCollapsed());
  protected readonly name = computed(() => this.change().path.split('/').pop() ?? '');
  protected readonly directory = computed(() => {
    const path = this.change().path;
    return path.includes('/') ? path.slice(0, path.lastIndexOf('/')) : '';
  });
  protected readonly fullPath = computed(() => {
    const change = this.change();
    return change.previousPath ? `${change.previousPath} → ${change.path}` : change.path;
  });
  protected readonly statusLetter = computed(() => STATUS_LETTERS[this.change().status] ?? '?');
  /** Untracked files are staged whole: git cannot apply part of them. */
  protected readonly actionsForHunks = computed(() =>
    this.change().status === FileChangeStatus.FileChangeStatusUntracked ? [] : this.hunkActions(),
  );

  protected toggle(): void {
    this.collapsedByUser.set(!this.collapsed());
  }

  protected act(kind: HunkActionKind, index: number): void {
    this.hunkActed.emit({ kind, path: this.change().path, hunk: this.change().hunks![index] });
  }
}

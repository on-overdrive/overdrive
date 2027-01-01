import { Component, computed, effect, input, output, signal } from '@angular/core';
import type { ImageVersions } from '@backend/features/diffs';
import { FileChangeStatus, type FileChange } from '@backend/domain';
import { Icon } from '@shared/icon/icon';
import type { ColoredText } from '../../code-highlighting';
import { DiffHunk } from '../diff-hunk/diff-hunk';
import { ImageDiff } from '../image-diff/image-diff';
import { isImage, type ImageLoader } from '../image-preview';
import type { HunkAction, HunkActionKind } from '../hunk-action';
import { TranslatePipe } from '../../i18n/translate-pipe';

/** The letter of each status of a file, as git writes it. */
export const STATUS_LETTERS: Record<string, string> = {
  [FileChangeStatus.FileChangeStatusAdded]: 'A',
  [FileChangeStatus.FileChangeStatusModified]: 'M',
  [FileChangeStatus.FileChangeStatusDeleted]: 'D',
  [FileChangeStatus.FileChangeStatusRenamed]: 'R',
  [FileChangeStatus.FileChangeStatusUntracked]: 'U',
};

/** The diff of one file, collapsible, with its hunks. */
@Component({
  selector: 'app-diff-file',
  imports: [TranslatePipe, Icon, DiffHunk, ImageDiff],
  templateUrl: './diff-file.html',
  styleUrl: './diff-file.css',
})
export class DiffFile {
  readonly change = input.required<FileChange>();
  readonly hunkActions = input<HunkActionKind[]>([]);
  readonly startCollapsed = input(false);
  /** Off in a tree, where the folders above tell it. */
  readonly showDirectory = input(true);
  /** Reads the image before and after, to preview a changed image. */
  readonly imageLoader = input<ImageLoader>();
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

  protected readonly previewsImage = computed(
    () => this.imageLoader() !== undefined && isImage(this.change().path),
  );
  protected readonly imageVersions = signal<ImageVersions | undefined>(undefined);
  protected readonly imageFailed = signal(false);

  /** The colours of the lines of each hunk, empty until they are read. */
  protected readonly colors = signal<ColoredText[][][]>([]);

  constructor() {
    effect(() => {
      const change = this.change();
      if (!this.collapsed() && !change.binary && change.hunks?.length) {
        void this.loadColors(change);
      }
    });
    // Reads the image again when it changes on disk while the file is open.
    effect(() => {
      const loader = this.imageLoader();
      const change = this.change();
      if (loader && !this.collapsed() && this.previewsImage()) {
        void this.loadImage(loader, change);
      }
    });
  }

  protected toggle(): void {
    this.collapsedByUser.set(!this.collapsed());
  }

  protected act(kind: HunkActionKind, index: number): void {
    this.hunkActed.emit({ kind, path: this.change().path, hunk: this.change().hunks![index] });
  }

  private async loadColors(change: FileChange): Promise<void> {
    try {
      const { colorHunks } = await import('../diff-highlighting');
      const colors = await colorHunks(change.path, change.hunks ?? []);
      if (this.change() === change) {
        this.colors.set(colors);
      }
    } catch {
      // The diff stays readable without colours.
    }
  }

  private async loadImage(loader: ImageLoader, change: FileChange): Promise<void> {
    try {
      const versions = await loader(change);
      if (this.change() === change) {
        this.imageVersions.set(versions);
        this.imageFailed.set(false);
      }
    } catch {
      this.imageFailed.set(true);
    }
  }
}

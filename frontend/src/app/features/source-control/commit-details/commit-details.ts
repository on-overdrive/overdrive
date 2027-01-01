import { DatePipe } from '@angular/common';
import { Component, computed, effect, input, signal } from '@angular/core';
import {
  Service as SourceControlService,
  type CommitDetails as Details,
  type CommitFile,
} from '@backend/features/sourcecontrol';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { CommitFileDialog } from '../commit-file-dialog/commit-file-dialog';

const SHORT_HASH_LENGTH = 7;
const LANE_WIDTH = 12;
const LANE_COLORS = ['var(--color-accent)', '#6b9ff0', '#e5a23a', '#c678dd', '#e06c75', '#56b6c2'];

/**
 * The expanded card of a commit: its whole message, author, date, references
 * and files, each opening its changes.
 */
@Component({
  selector: 'app-commit-details',
  imports: [TranslatePipe, DatePipe, CommitFileDialog],
  templateUrl: './commit-details.html',
  styleUrl: './commit-details.css',
})
export class CommitDetails {
  readonly worktreePath = input.required<string>();
  readonly hash = input.required<string>();
  /** Lanes of the graph, and those whose line runs past the card. */
  readonly lanes = input.required<number>();
  readonly continuingLanes = input.required<number[]>();

  protected readonly laneWidth = LANE_WIDTH;
  protected readonly shortHashLength = SHORT_HASH_LENGTH;
  protected readonly details = signal<Details | undefined>(undefined);
  protected readonly failure = signal('');
  /** The file whose changes show in a dialog. */
  protected readonly openedFile = signal<CommitFile | undefined>(undefined);
  /** The whole subject, which the row cuts to its width. */
  protected readonly subject = computed(() => (this.details()?.message ?? '').split('\n', 1)[0]);
  protected readonly body = computed(() => {
    const message = this.details()?.message ?? '';
    const newline = message.indexOf('\n');
    return newline < 0 ? '' : message.slice(newline + 1).trim();
  });
  protected readonly additions = computed(() =>
    (this.details()?.files ?? []).reduce((sum, file) => sum + file.additions, 0),
  );
  protected readonly deletions = computed(() =>
    (this.details()?.files ?? []).reduce((sum, file) => sum + file.deletions, 0),
  );

  constructor() {
    effect(() => void this.load(this.worktreePath(), this.hash()));
  }

  protected colorOf(lane: number): string {
    return LANE_COLORS[lane % LANE_COLORS.length];
  }

  protected nameOf(path: string): string {
    return path.split('/').pop() ?? path;
  }

  protected directoryOf(path: string): string {
    return path.includes('/') ? path.slice(0, path.lastIndexOf('/')) : '';
  }

  private async load(worktreePath: string, hash: string): Promise<void> {
    this.details.set(undefined);
    this.openedFile.set(undefined);
    this.failure.set('');
    if (!inDesktopHost()) {
      return;
    }
    try {
      this.details.set(await SourceControlService.CommitDetails(worktreePath, hash));
    } catch (error) {
      this.failure.set(readFailure(error).message);
    }
  }
}

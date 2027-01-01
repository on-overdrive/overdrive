import { Component, input, output } from '@angular/core';
import type { Hunk } from '@backend/domain';
import { IconButton } from '@shared/icon-button/icon-button';
import type { ColoredText } from '../../code-highlighting';
import { DiffLine } from '../diff-line/diff-line';
import { HUNK_ACTION_PRESENTATION, type HunkActionKind } from '../hunk-action';

/** A block of changed lines, with optional stage, unstage or discard. */
@Component({
  selector: 'app-diff-hunk',
  imports: [DiffLine, IconButton],
  templateUrl: './diff-hunk.html',
  styleUrl: './diff-hunk.css',
})
export class DiffHunk {
  readonly hunk = input.required<Hunk>();
  /** The colours of each line, once they are read. */
  readonly colors = input<ColoredText[][]>();
  readonly actions = input<HunkActionKind[]>([]);
  readonly acted = output<HunkActionKind>();
  protected readonly presentation = HUNK_ACTION_PRESENTATION;
}

import { Component, input, output } from '@angular/core';
import type { Hunk } from '@backend/domain';
import { IconButton } from '@shared/icon-button';
import type { ColoredText } from '../code-highlighting';
import { DiffLine } from './diff-line';
import { HUNK_ACTION_PRESENTATION, type HunkActionKind } from './hunk-action';

/** A block of changed lines, with optional stage, unstage or discard. */
@Component({
  selector: 'app-diff-hunk',
  imports: [DiffLine, IconButton],
  template: `
    <header>
      <span class="range monospace">{{ hunk().header }}</span>
      @for (action of actions(); track action) {
        <app-icon-button
          [icon]="presentation[action].icon"
          [label]="presentation[action].label"
          [size]="14"
          [tone]="action === 'discard' ? 'danger' : 'neutral'"
          (pressed)="acted.emit(action)"
        />
      }
    </header>
    @for (line of hunk().lines; track $index) {
      <app-diff-line [line]="line" [colors]="colors()?.[$index]" />
    }
  `,
  styles: `
    header {
      display: flex;
      align-items: center;
      gap: var(--space-1);
      padding: 0 var(--space-3);
      background: var(--color-diff-hunk);
    }
    .range {
      flex: 1;
      overflow: hidden;
      color: var(--color-text-muted);
      font-size: var(--text-xs);
      line-height: 24px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  `,
})
export class DiffHunk {
  readonly hunk = input.required<Hunk>();
  /** The colours of each line, once they are read. */
  readonly colors = input<ColoredText[][]>();
  readonly actions = input<HunkActionKind[]>([]);
  readonly acted = output<HunkActionKind>();
  protected readonly presentation = HUNK_ACTION_PRESENTATION;
}

import { Component, computed, inject, input, output } from '@angular/core';
import { ReferenceKind, type Commit } from '@backend/features/sourcecontrol';
import { I18nStore } from '@shared/i18n/i18n-store';
import { timeSince } from '@shared/time-since';
import type { GraphEdge, GraphRow } from '../commit-graph';

const LANE_WIDTH = 12;
const ROW_HEIGHT = 40;
const DOT_RADIUS = 4;
const SHORT_HASH_LENGTH = 7;
/** Colors of the lanes, in turn. */
const LANE_COLORS = ['var(--color-accent)', '#6b9ff0', '#e5a23a', '#c678dd', '#e06c75', '#56b6c2'];

/**
 * A commit of the history: its piece of the graph, its subject and its
 * references. A click expands it; a right click opens its actions.
 */
@Component({
  selector: 'app-commit-row',
  host: {
    role: 'button',
    tabindex: '0',
    '[attr.aria-expanded]': 'expanded()',
    '[class.expanded]': 'expanded()',
    '(click)': 'toggled.emit()',
    '(keydown.enter)': 'toggled.emit()',
    '(contextmenu)': 'menuRequested.emit($event)',
  },
  templateUrl: './commit-row.html',
  styleUrl: './commit-row.css',
})
export class CommitRow {
  readonly commit = input.required<Commit>();
  readonly row = input.required<GraphRow>();
  /** Lanes of the widest row, so every subject starts at the same place. */
  readonly lanes = input.required<number>();
  readonly expanded = input(false);
  readonly toggled = output<void>();
  readonly menuRequested = output<MouseEvent>();

  protected readonly laneWidth = LANE_WIDTH;
  protected readonly rowHeight = ROW_HEIGHT;
  protected readonly dotRadius = DOT_RADIUS;
  protected readonly shortHash = computed(() => this.commit().hash.slice(0, SHORT_HASH_LENGTH));
  private readonly i18n = inject(I18nStore);
  protected readonly when = computed(() =>
    timeSince(this.commit().timestamp * 1000, this.i18n.language()),
  );
  /** The branch of the worktree first. */
  protected readonly references = computed(() =>
    [...(this.commit().references ?? [])].sort(
      (first, second) =>
        Number(second.kind === ReferenceKind.ReferenceKindHead) -
        Number(first.kind === ReferenceKind.ReferenceKindHead),
    ),
  );

  protected centerOf(lane: number): number {
    return lane * LANE_WIDTH + LANE_WIDTH / 2;
  }

  protected colorOf(lane: number): string {
    return LANE_COLORS[lane % LANE_COLORS.length];
  }

  /** A curve from the top of the row, or the dot, to the dot or the bottom. */
  protected pathOf(edge: GraphEdge): string {
    const middle = ROW_HEIGHT / 2;
    const [startY, endY] =
      edge.kind === 'through'
        ? [0, ROW_HEIGHT]
        : edge.kind === 'in'
          ? [0, middle]
          : [middle, ROW_HEIGHT];
    const startX = this.centerOf(edge.from);
    const endX = this.centerOf(edge.to);
    const bend = (startY + endY) / 2;
    return `M${startX} ${startY} C${startX} ${bend} ${endX} ${bend} ${endX} ${endY}`;
  }
}

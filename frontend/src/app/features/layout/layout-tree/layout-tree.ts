import { Component, computed, inject, input } from '@angular/core';
import { LayoutNodeKind, SplitDirection, type LayoutNode, type Task } from '@backend/domain';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SplitHandle } from '@shared/split-handle/split-handle';
import { LayoutPane } from '../layout-pane/layout-pane';
import { LayoutsStore } from '../layouts-store';

/** Draws a layout node: a pane, or a split of nested nodes. */
@Component({
  selector: 'app-layout-tree',
  imports: [LayoutPane, SplitHandle, LayoutTree, TranslatePipe],
  templateUrl: './layout-tree.html',
  styleUrl: './layout-tree.css',
})
export class LayoutTree {
  readonly task = input.required<Task>();
  readonly node = input.required<LayoutNode>();
  readonly path = input<number[]>([]);

  private readonly layouts = inject(LayoutsStore);
  protected readonly isPane = computed(
    () => this.node().kind === LayoutNodeKind.LayoutNodeKindPane,
  );
  protected readonly horizontal = computed(
    () => this.node().direction !== SplitDirection.SplitDirectionVertical,
  );

  protected ratioOf(index: number): number {
    return this.node().ratios?.[index] ?? 1;
  }

  protected childPath(index: number): number[] {
    return [...this.path(), index];
  }

  /** Follows a handle that moved by some pixels: the layout keeps shares of the split. */
  protected resize(boundaryIndex: number, pixels: number, split: HTMLElement): void {
    const size = this.horizontal() ? split.clientWidth : split.clientHeight;
    if (size) {
      this.layouts.resize(this.task().id, this.path(), boundaryIndex, pixels / size);
    }
  }
}

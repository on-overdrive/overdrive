import { Component, computed, inject, input } from '@angular/core';
import { LayoutNodeKind, SplitDirection, type LayoutNode, type Task } from '@backend/domain';
import { LayoutPane } from '../layout-pane/layout-pane';
import { LayoutsStore } from '../layouts-store';
import { SplitHandle } from '../split-handle/split-handle';

/** Draws a layout node: a pane, or a split of nested nodes. */
@Component({
  selector: 'app-layout-tree',
  imports: [LayoutPane, SplitHandle, LayoutTree],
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
  protected readonly direction = computed(
    () => this.node().direction ?? SplitDirection.SplitDirectionHorizontal,
  );
  protected readonly horizontal = computed(
    () => this.direction() === SplitDirection.SplitDirectionHorizontal,
  );

  protected ratioOf(index: number): number {
    return this.node().ratios?.[index] ?? 1;
  }

  protected childPath(index: number): number[] {
    return [...this.path(), index];
  }

  protected resize(boundaryIndex: number, delta: number): void {
    this.layouts.resize(this.task().id, this.path(), boundaryIndex, delta);
  }
}

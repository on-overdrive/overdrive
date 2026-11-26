import { Component, computed, inject, input } from '@angular/core';
import { LayoutNodeKind, SplitDirection, type LayoutNode, type Task } from '@backend/domain';
import { LayoutPane } from './layout-pane';
import { LayoutsStore } from './layouts-store';
import { SplitHandle } from './split-handle';

/** Draws a layout node: a pane, or a split of nested nodes. */
@Component({
  selector: 'app-layout-tree',
  imports: [LayoutPane, SplitHandle, LayoutTree],
  template: `
    @if (isPane()) {
      <app-layout-pane [task]="task()" [node]="node()" />
    } @else {
      <div class="split" [class.horizontal]="horizontal()">
        @for (
          child of node().children;
          track child.paneId ?? $index;
          let index = $index, last = $last
        ) {
          <div class="cell" [style.flex-grow]="ratioOf(index)">
            <app-layout-tree [task]="task()" [node]="child" [path]="childPath(index)" />
          </div>
          @if (!last) {
            <app-split-handle [direction]="direction()" (moved)="resize(index, $event)" />
          }
        }
      </div>
    }
  `,
  styles: `
    :host {
      display: flex;
      width: 100%;
      height: 100%;
      min-width: 0;
      min-height: 0;
    }
    .split {
      display: flex;
      flex-direction: column;
      width: 100%;
      height: 100%;
    }
    .split.horizontal {
      flex-direction: row;
    }
    .cell {
      display: flex;
      flex-basis: 0;
      min-width: 0;
      min-height: 0;
    }
  `,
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

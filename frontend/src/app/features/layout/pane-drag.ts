import { computed, inject } from '@angular/core';
import type { DropEdge } from './drag-operations';
import { LayoutDragStore } from './layout-drag-store';
import { LayoutsStore } from './layouts-store';

/** The pane dragged from, or dropped on. */
export interface PaneDragHost {
  taskId: () => string;
  paneId: () => string;
}

/**
 * The drags of a pane: moving it by its header, and taking another pane or a
 * tab dropped on it. Built in the injection context of the pane.
 */
export class PaneDrag {
  readonly drags = inject(LayoutDragStore);
  private readonly layouts = inject(LayoutsStore);
  /** What a drag over this pane would do: move a pane here, or merge a tab. */
  readonly target = computed<'pane' | 'tab' | undefined>(() => {
    const drag = this.drags.dragging();
    const taskId = this.host.taskId();
    if (!drag || drag.taskId !== taskId) {
      return undefined;
    }
    if (drag.kind === 'pane') {
      return drag.id === this.host.paneId() ? undefined : 'pane';
    }
    return drag.id === this.layouts.tabOf(taskId, this.host.paneId()) ? undefined : 'tab';
  });

  constructor(private readonly host: PaneDragHost) {}

  start(event: DragEvent): void {
    this.drags.start(event, { kind: 'pane', taskId: this.host.taskId(), id: this.host.paneId() });
  }

  drop(edge: DropEdge): void {
    const drag = this.drags.dragging();
    this.drags.end();
    if (!drag) {
      return;
    }
    const taskId = this.host.taskId();
    if (drag.kind === 'pane') {
      this.layouts.movePane(taskId, drag.id, this.host.paneId(), edge);
    } else if (edge !== 'center') {
      this.layouts.mergeTab(taskId, drag.id, this.host.paneId(), edge);
    }
  }
}

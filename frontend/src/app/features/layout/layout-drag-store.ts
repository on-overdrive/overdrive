import { Injectable, signal } from '@angular/core';

/** What is being dragged: a pane by its header, or a tab. */
export interface LayoutDrag {
  kind: 'pane' | 'tab';
  taskId: string;
  id: string;
}

/**
 * The pane or tab being dragged. Drop targets read it while the pointer
 * moves, which the data of a browser drag does not allow.
 */
@Injectable({ providedIn: 'root' })
export class LayoutDragStore {
  readonly dragging = signal<LayoutDrag | undefined>(undefined);

  start(event: DragEvent, drag: LayoutDrag): void {
    event.dataTransfer?.setData('text/plain', drag.id);
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = 'move';
    }
    this.dragging.set(drag);
  }

  end(): void {
    this.dragging.set(undefined);
  }
}

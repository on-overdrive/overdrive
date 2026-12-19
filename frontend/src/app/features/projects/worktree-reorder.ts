import { Directive, computed, inject, input, signal } from '@angular/core';
import type { Task } from '@backend/domain';
import type { DropPlace } from '@core/workspace/bot-order';
import { WorktreeOrderStore } from '@core/workspace/worktree-order-store';

/** The lines that show where a dragged worktree lands. */
const DROP_LINES: Record<DropPlace, string> = {
  before: '0 -2px 0 0 var(--color-accent)',
  after: '0 2px 0 0 var(--color-accent)',
};
const DRAGGED_OPACITY = 0.45;

/** Makes the row of a worktree draggable, to reorder the worktrees of its project. */
@Directive({
  selector: '[appWorktreeReorder]',
  host: {
    draggable: 'true',
    '[style.opacity]': 'dragged() ? draggedOpacity : null',
    '[style.box-shadow]': 'indicator()',
    '(dragstart)': 'start($event)',
    '(dragend)': 'order.dragging.set(undefined)',
    '(dragover)': 'over($event)',
    '(dragleave)': 'place.set(undefined)',
    '(drop)': 'drop($event)',
  },
})
export class WorktreeReorder {
  readonly task = input.required<Task>({ alias: 'appWorktreeReorder' });

  protected readonly order = inject(WorktreeOrderStore);
  protected readonly draggedOpacity = DRAGGED_OPACITY;
  protected readonly place = signal<DropPlace | undefined>(undefined);
  protected readonly dragged = computed(() => this.order.dragging()?.id === this.task().id);
  protected readonly indicator = computed(() => {
    const place = this.place();
    return place ? DROP_LINES[place] : null;
  });

  protected start(event: DragEvent): void {
    // While the title is edited, a drag selects its text.
    if ((event.currentTarget as HTMLElement).querySelector('input')) {
      event.preventDefault();
      return;
    }
    this.order.dragging.set(this.task());
    event.dataTransfer?.setData('text/plain', this.task().id);
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = 'move';
    }
  }

  protected over(event: DragEvent): void {
    const dragged = this.order.dragging();
    if (!dragged || this.dragged() || dragged.projectId !== this.task().projectId) {
      return;
    }
    event.preventDefault();
    const bounds = (event.currentTarget as HTMLElement).getBoundingClientRect();
    this.place.set(event.clientY < bounds.top + bounds.height / 2 ? 'before' : 'after');
  }

  protected drop(event: DragEvent): void {
    const dragged = this.order.dragging();
    const place = this.place();
    this.place.set(undefined);
    this.order.dragging.set(undefined);
    if (dragged && place) {
      event.preventDefault();
      void this.order.drop(dragged, this.task(), place);
    }
  }
}

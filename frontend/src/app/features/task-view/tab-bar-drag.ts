import { signal } from '@angular/core';
import type { LayoutTab } from '@backend/domain';
import type { LayoutDragStore } from '@features/layout/layout-drag-store';
import type { LayoutsStore } from '@features/layout/layouts-store';

/** Where a drag over the tab bar would land. */
export type TabDropIndicator =
  { kind: 'tab'; tabId: string; place: 'before' | 'after' | 'into' } | { kind: 'newTab' };

/**
 * Drags in the tab bar of a workspace: a tab moves before or after another,
 * a pane joins a tab, or gets a tab of its own on the free space.
 */
export class TabBarDrag {
  constructor(
    private readonly taskId: () => string,
    private readonly layouts: LayoutsStore,
    private readonly drags: LayoutDragStore,
  ) {}

  /** Where a dragged tab or pane would land in the bar. */
  readonly indicator = signal<TabDropIndicator | undefined>(undefined);

  isIndicated(tab: LayoutTab, place: 'before' | 'after' | 'into'): boolean {
    const indicator = this.indicator();
    return indicator?.kind === 'tab' && indicator.tabId === tab.id && indicator.place === place;
  }

  startDrag(event: DragEvent, tab: LayoutTab): void {
    this.drags.start(event, { kind: 'tab', taskId: this.taskId(), id: tab.id });
  }

  endDrag(): void {
    this.drags.end();
    this.indicator.set(undefined);
  }

  hoverTab(event: DragEvent, tab: LayoutTab): void {
    const drag = this.ownDrag();
    if (!drag) {
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    if (drag.kind === 'pane') {
      const inTab = this.layouts.tabOf(this.taskId(), drag.id) === tab.id;
      this.indicator.set(
        inTab || tab.filePath ? undefined : { kind: 'tab', tabId: tab.id, place: 'into' },
      );
      return;
    }
    if (drag.id === tab.id) {
      this.indicator.set(undefined);
      return;
    }
    const box = (event.currentTarget as HTMLElement).getBoundingClientRect();
    const place = event.clientX > box.left + box.width / 2 ? 'after' : 'before';
    this.indicator.set({ kind: 'tab', tabId: tab.id, place });
  }

  dropOnTab(event: DragEvent, tab: LayoutTab): void {
    event.preventDefault();
    event.stopPropagation();
    const drag = this.ownDrag();
    const indicator = this.indicator();
    this.endDrag();
    if (!drag || indicator?.kind !== 'tab') {
      return;
    }
    if (drag.kind === 'pane') {
      this.layouts.movePaneToTab(this.taskId(), drag.id, tab.id);
    } else {
      this.layouts.moveTab(this.taskId(), drag.id, tab.id, indicator.place === 'after');
    }
  }

  hoverBar(event: DragEvent): void {
    const drag = this.ownDrag();
    if (drag?.kind === 'pane') {
      event.preventDefault();
      this.indicator.set({ kind: 'newTab' });
    }
  }

  dropOnBar(event: DragEvent): void {
    event.preventDefault();
    const drag = this.ownDrag();
    this.endDrag();
    if (drag?.kind === 'pane') {
      this.layouts.movePaneToTab(this.taskId(), drag.id);
    }
  }

  /** The drag under way, when it belongs to this workspace. */
  private ownDrag() {
    const drag = this.drags.dragging();
    return drag?.taskId === this.taskId() ? drag : undefined;
  }
}

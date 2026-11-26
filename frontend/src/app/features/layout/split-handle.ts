import { Component, input, output } from '@angular/core';
import { SplitDirection } from '@backend/domain';

/** The draggable boundary between two panes; it reports moves as a share. */
@Component({
  selector: 'app-split-handle',
  template: '',
  host: {
    role: 'separator',
    '[attr.aria-orientation]': "direction() === 'horizontal' ? 'vertical' : 'horizontal'",
    '[class.horizontal]': "direction() === 'horizontal'",
    '(pointerdown)': 'start($event)',
  },
  styles: `
    :host {
      flex: none;
      position: relative;
      z-index: 1;
      background: var(--color-border);
    }
    :host(.horizontal) {
      width: 1px;
      cursor: col-resize;
    }
    :host(:not(.horizontal)) {
      height: 1px;
      cursor: row-resize;
    }
    :host::after {
      content: '';
      position: absolute;
      inset: -3px;
    }
    :host(:hover) {
      background: var(--color-accent);
    }
  `,
})
export class SplitHandle {
  readonly direction = input.required<SplitDirection>();
  readonly moved = output<number>();

  protected start(event: PointerEvent): void {
    const handle = event.currentTarget as HTMLElement;
    const container = handle.parentElement;
    if (!container) {
      return;
    }
    event.preventDefault();
    handle.setPointerCapture(event.pointerId);
    const horizontal = this.direction() === SplitDirection.SplitDirectionHorizontal;
    const size = horizontal ? container.clientWidth : container.clientHeight;
    let previous = horizontal ? event.clientX : event.clientY;

    const move = (moveEvent: PointerEvent) => {
      const current = horizontal ? moveEvent.clientX : moveEvent.clientY;
      if (size > 0 && current !== previous) {
        this.moved.emit((current - previous) / size);
        previous = current;
      }
    };
    const stop = () => {
      handle.removeEventListener('pointermove', move);
      handle.removeEventListener('pointerup', stop);
    };
    handle.addEventListener('pointermove', move);
    handle.addEventListener('pointerup', stop);
  }
}

import { Component, input, output } from '@angular/core';
import { ResizeHandle, type ResizeAxis } from '../resize-handle/resize-handle';

/**
 * The gap between two panes, holding the shared resize handle, which shows a
 * grip on hover. The panes of a workspace and the islands of the factory are
 * set apart by it.
 */
@Component({
  selector: 'app-split-handle',
  imports: [ResizeHandle],
  template: `<app-resize-handle
    [axis]="axis()"
    [label]="label()"
    (moved)="moved.emit($event)"
    (reset)="reset.emit()"
  />`,
  host: { '[class.horizontal]': "axis() === 'horizontal'" },
  styleUrl: './split-handle.css',
})
export class SplitHandle {
  readonly axis = input.required<ResizeAxis>();
  /** What it resizes, for assistive technology. */
  readonly label = input.required<string>();
  /** How far it went, in pixels, towards the end of a line or the bottom. */
  readonly moved = output<number>();
  readonly reset = output<void>();
}

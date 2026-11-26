import { Component, ElementRef, inject, input, output } from '@angular/core';
import { SplitDirection } from '@backend/domain';
import { ResizeHandle } from '@shared/resize-handle';

/**
 * The boundary between two panes: a one pixel line holding the shared
 * resize handle, which shows a grip on hover. It reports moves as a share of
 * the split.
 */
@Component({
  selector: 'app-split-handle',
  imports: [ResizeHandle],
  template: `<app-resize-handle
    [axis]="horizontal() ? 'horizontal' : 'vertical'"
    label="Resize the panes"
    (moved)="move($event)"
    (reset)="reset.emit()"
  />`,
  host: { '[class.horizontal]': 'horizontal()' },
  styles: `
    :host {
      position: relative;
      flex: none;
      background: var(--color-border);
    }
    :host(.horizontal) {
      width: 1px;
    }
    :host(:not(.horizontal)) {
      height: 1px;
    }
    :host(.horizontal) app-resize-handle {
      left: -4px;
    }
    :host(:not(.horizontal)) app-resize-handle {
      top: -4px;
    }
  `,
})
export class SplitHandle {
  readonly direction = input.required<SplitDirection>();
  readonly moved = output<number>();
  readonly reset = output<void>();
  private readonly element = inject<ElementRef<HTMLElement>>(ElementRef);

  protected horizontal(): boolean {
    return this.direction() === SplitDirection.SplitDirectionHorizontal;
  }

  protected move(pixels: number): void {
    const container = this.element.nativeElement.parentElement;
    const size = this.horizontal() ? container?.clientWidth : container?.clientHeight;
    if (size) {
      this.moved.emit(pixels / size);
    }
  }
}

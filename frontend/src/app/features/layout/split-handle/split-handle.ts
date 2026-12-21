import { Component, ElementRef, inject, input, output } from '@angular/core';
import { SplitDirection } from '@backend/domain';
import { ResizeHandle } from '@shared/resize-handle/resize-handle';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * The boundary between two panes: a one pixel line holding the shared
 * resize handle, which shows a grip on hover. It reports moves as a share of
 * the split.
 */
@Component({
  selector: 'app-split-handle',
  imports: [TranslatePipe, ResizeHandle],
  template: `<app-resize-handle
    [axis]="horizontal() ? 'horizontal' : 'vertical'"
    [label]="'Resize the panes' | t"
    (moved)="move($event)"
    (reset)="reset.emit()"
  />`,
  host: { '[class.horizontal]': 'horizontal()' },
  styleUrl: './split-handle.css',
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

import { computed, DestroyRef, ElementRef, inject, linkedSignal, signal } from '@angular/core';
import type { Point, StageBox } from './graph-geometry';
import {
  centered,
  MESSAGE_BOX_ROOM,
  scaledAround,
  toGraph,
  type Size,
  type Viewport,
} from './graph-viewport';

/**
 * What the user sees of the graph. It stays centered until they move it, and
 * is centered again for another workflow. Made in an injection context, by the
 * component whose element shows the graph.
 */
export class GraphView {
  private readonly element = inject<ElementRef<HTMLElement>>(ElementRef).nativeElement;
  private readonly size = signal<Size>({ width: 0, height: 0 });
  /** Where the user moved the graph, if they did. */
  private readonly moved;
  readonly viewport;

  constructor(boxes: () => readonly StageBox[], workflowId: () => string | undefined) {
    this.moved = linkedSignal<string | undefined, Viewport | undefined>({
      source: workflowId,
      computation: () => undefined,
    });
    this.viewport = computed(() => this.moved() ?? centered(boxes(), this.freeSize()));
    if (typeof ResizeObserver !== 'undefined') {
      const observer = new ResizeObserver(([entry]) => {
        const { width, height } = entry.contentRect;
        this.size.set({ width, height });
      });
      observer.observe(this.element);
      inject(DestroyRef).onDestroy(() => observer.disconnect());
    }
  }

  /** Stops centering, so that the graph holds still while a stage moves. */
  hold(): void {
    this.moved.set(this.viewport());
  }

  place(origin: Point): void {
    this.moved.set({ ...this.viewport(), x: origin.x, y: origin.y });
  }

  /** Changes the scale around a point of the element, its middle by default. */
  scaleTo(scale: number, around: Point = this.middle()): void {
    this.moved.set(scaledAround(this.viewport(), around, scale));
  }

  recenter(): void {
    this.moved.set(undefined);
  }

  /** The point of the element under the pointer. */
  pointOf(event: { clientX: number; clientY: number }): Point {
    const bounds = this.element.getBoundingClientRect();
    return { x: event.clientX - bounds.left, y: event.clientY - bounds.top };
  }

  /** The place of the graph under the pointer. */
  placeOf(event: { clientX: number; clientY: number }): Point {
    return toGraph(this.viewport(), this.pointOf(event));
  }

  /** The part of the element the message box leaves free, when it is tall enough. */
  private freeSize(): Size {
    const { width, height } = this.size();
    return { width, height: height > 2 * MESSAGE_BOX_ROOM ? height - MESSAGE_BOX_ROOM : height };
  }

  private middle(): Point {
    return { x: this.size().width / 2, y: this.size().height / 2 };
  }
}

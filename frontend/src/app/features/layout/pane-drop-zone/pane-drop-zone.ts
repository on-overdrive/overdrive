import { Component, ElementRef, inject, input, output, signal } from '@angular/core';
import { edgeAt, type DropEdge } from '../drag-operations';

/**
 * Covers a pane while something is dragged, and shows where it would land:
 * a half beside an edge, or the whole pane to swap with it.
 */
@Component({
  selector: 'app-pane-drop-zone',
  host: {
    '(dragover)': 'hover($event)',
    '(dragleave)': 'edge.set(undefined)',
    '(drop)': 'drop($event)',
  },
  template: `
    @if (edge(); as edge) {
      <div class="preview" [attr.data-edge]="edge">
        <span>{{ labels[edge] }}</span>
      </div>
    }
  `,
  styleUrl: './pane-drop-zone.css',
})
export class PaneDropZone {
  /** Whether the centre swaps panes; a tab only lands beside an edge. */
  readonly centerAllowed = input(true);
  readonly dropped = output<DropEdge>();

  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  protected readonly edge = signal<DropEdge | undefined>(undefined);
  protected readonly labels: Record<DropEdge, string> = {
    left: 'Left',
    right: 'Right',
    top: 'Top',
    bottom: 'Bottom',
    center: 'Swap',
  };

  protected hover(event: DragEvent): void {
    event.preventDefault();
    if (event.dataTransfer) {
      event.dataTransfer.dropEffect = 'move';
    }
    this.edge.set(this.edgeOf(event));
  }

  protected drop(event: DragEvent): void {
    event.preventDefault();
    const edge = this.edgeOf(event);
    this.edge.set(undefined);
    this.dropped.emit(edge);
  }

  private edgeOf(event: DragEvent): DropEdge {
    const box = this.host.nativeElement.getBoundingClientRect();
    const edge = edgeAt(event.clientX - box.left, event.clientY - box.top, box.width, box.height);
    return edge === 'center' && !this.centerAllowed() ? 'right' : edge;
  }
}

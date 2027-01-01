import { Component, computed, ElementRef, inject, input, output, signal } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * A rounded panel of the factory beside another one. Its grip, dragged onto
 * the other island or moved with the arrow keys, asks to swap them.
 */
@Component({
  selector: 'app-island',
  imports: [TranslatePipe],
  templateUrl: './island.html',
  styleUrl: './island.css',
  host: { '[class.carried]': 'offset() !== undefined', '[class.leaving]': 'leaving()' },
})
export class Island {
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);

  /** What the grip moves, for assistive technology. */
  readonly label = input.required<string>();
  /** Whether it comes before the other island, in the direction of the language. */
  readonly first = input(false);
  readonly swapped = output();

  /** How far the pointer carried it, in pixels. */
  protected readonly offset = signal<number | undefined>(undefined);
  /** Whether the pointer is out of its place: dropped there, the islands swap. */
  protected readonly leaving = signal(false);
  /**
   * None at rest, rather than a move of nothing: that would place the lists
   * opened in the island from its corner, not from that of the window.
   */
  protected readonly shift = computed(() => {
    const offset = this.offset();
    return offset === undefined ? null : `${offset}px`;
  });
  private start = 0;

  protected take(event: PointerEvent): void {
    if (event.button === 0) {
      (event.currentTarget as HTMLElement).setPointerCapture?.(event.pointerId);
      this.start = event.clientX;
      this.offset.set(0);
    }
  }

  protected carry(event: PointerEvent): void {
    if (this.offset() === undefined) {
      return;
    }
    const { left, right } = this.host.nativeElement.getBoundingClientRect();
    this.offset.set(event.clientX - this.start);
    this.leaving.set(event.clientX < left || event.clientX > right);
  }

  protected drop(): void {
    const leaving = this.leaving();
    this.putBack();
    if (leaving) {
      this.swapped.emit();
    }
  }

  protected putBack(): void {
    this.offset.set(undefined);
    this.leaving.set(false);
  }

  protected nudge(event: KeyboardEvent): void {
    const rightToLeft = document.documentElement.dir === 'rtl';
    const towardsTheOther = this.first() !== rightToLeft ? 'ArrowRight' : 'ArrowLeft';
    if (event.key === towardsTheOther) {
      event.preventDefault();
      this.swapped.emit();
    }
  }
}

import {
  afterNextRender,
  Component,
  DestroyRef,
  ElementRef,
  inject,
  input,
  linkedSignal,
  signal,
  viewChild,
} from '@angular/core';
import { TranslatePipe } from '../i18n/translate-pipe';

/** The first lines of a long text, which unfolds. What fits shows whole, without a button. */
@Component({
  selector: 'app-excerpt',
  imports: [TranslatePipe],
  templateUrl: './excerpt.html',
  styleUrl: './excerpt.css',
})
export class Excerpt {
  readonly lines = input(6);
  /** What the text is: another one shows folded again. */
  readonly of = input<unknown>();

  protected readonly open = linkedSignal({ source: this.of, computation: () => false });
  /** Whether the text is longer than what shows of it folded. */
  protected readonly long = signal(false);
  private readonly window = viewChild.required<ElementRef<HTMLElement>>('window');
  private readonly whole = viewChild.required<ElementRef<HTMLElement>>('whole');

  constructor() {
    const destroyed = inject(DestroyRef);
    afterNextRender(() => {
      if (typeof ResizeObserver === 'undefined') {
        return;
      }
      const observer = new ResizeObserver(() => this.measure());
      observer.observe(this.window().nativeElement);
      observer.observe(this.whole().nativeElement);
      destroyed.onDestroy(() => observer.disconnect());
    });
  }

  private measure(): void {
    if (!this.open()) {
      const { offsetHeight } = this.whole().nativeElement;
      this.long.set(offsetHeight > this.window().nativeElement.clientHeight + 1);
    }
  }
}

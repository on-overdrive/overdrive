import {
  Component,
  ElementRef,
  afterEveryRender,
  computed,
  inject,
  signal,
  viewChild,
} from '@angular/core';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { Autofocus } from '@shared/autofocus';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { KeyboardHint } from '@shared/keyboard-hint';
import { placeCard, visibleArea, type Area } from './tour-placement';
import { TOUR_STEPS } from './tour-steps';
import { TourStore } from './tour-store';

/**
 * Shows the basics one at a time, beside the real button of each. A step whose
 * button is not on screen tells where to find it instead.
 */
@Component({
  selector: 'app-tour',
  imports: [Autofocus, TranslatePipe, KeyboardHint],
  host: {
    '(document:keydown.escape)': 'closeOnEscape($event)',
    '(window:resize)': 'measure()',
  },
  templateUrl: './tour.html',
  styleUrl: './tour.css',
})
export class Tour {
  protected readonly tour = inject(TourStore);
  private readonly registry = inject(CommandRegistry);
  private readonly card = viewChild.required<ElementRef<HTMLElement>>('card');

  protected readonly steps = TOUR_STEPS;
  protected readonly index = signal(0);
  protected readonly step = computed(() => TOUR_STEPS[this.index()]);
  protected readonly last = computed(() => this.index() === TOUR_STEPS.length - 1);
  protected readonly shortcut = computed(
    () =>
      this.registry.commands().find((command) => command.identifier === this.step().command)
        ?.shortcut,
  );

  protected readonly area = signal<Area | undefined>(undefined, { equal: sameValues });
  protected readonly position = signal({ top: 0, left: 0 }, { equal: sameValues });

  constructor() {
    // The buttons come and go as the projects and the terminals load.
    afterEveryRender({ read: () => this.measure() });
  }

  protected next(): void {
    if (this.last()) {
      this.tour.close();
    } else {
      this.index.set(this.index() + 1);
    }
  }

  protected measure(): void {
    const viewport = { width: window.innerWidth, height: window.innerHeight };
    const anchors = document.querySelectorAll(`[data-tour="${this.step().anchor}"]`);
    const card = this.card().nativeElement;
    const area = visibleArea(anchors, viewport);
    this.area.set(area);
    this.position.set(
      placeCard(area, { width: card.offsetWidth, height: card.offsetHeight }, viewport),
    );
  }

  /** Escape already handled, by a menu over the tour, leaves it open. */
  protected closeOnEscape(event: Event): void {
    if (!event.defaultPrevented) {
      this.tour.close();
    }
  }
}

function sameValues(first: unknown, second: unknown): boolean {
  return JSON.stringify(first) === JSON.stringify(second);
}

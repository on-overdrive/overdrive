import {
  Component,
  ElementRef,
  afterEveryRender,
  computed,
  inject,
  signal,
  viewChild,
} from '@angular/core';
import { UnpromptedDialogs } from '@core/dialogs/unprompted-dialogs';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { ProjectsStore } from '@core/workspace/projects-store';
import { Autofocus } from '@shared/autofocus';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { KeyboardHint } from '@shared/keyboard-hint/keyboard-hint';
import { placeCard, visibleArea, type Area } from '../tour-placement';
import { TourSample } from '../tour-sample/tour-sample';
import { TOUR_STEPS } from '../tour-steps';
import { TourStore } from '../tour-store';

/**
 * Shows the basics one at a time, beside the real button of each. A step whose
 * button is not on screen shows a sample of it, and tells where to find it.
 */
@Component({
  selector: 'app-tour',
  imports: [Autofocus, TranslatePipe, KeyboardHint, TourSample],
  host: {
    '(document:keydown.escape)': 'closeOnEscape($event)',
    '(window:resize)': 'measure()',
  },
  templateUrl: './tour.html',
  styleUrl: './tour.css',
})
export class Tour {
  protected readonly tour = inject(TourStore);
  protected readonly projects = inject(ProjectsStore);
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

  /** Whether a sample stands in for the element of the step. */
  protected readonly sampled = signal(false);
  protected readonly sidebar = signal<Area | undefined>(undefined, { equal: sameValues });
  protected readonly main = signal<Area | undefined>(undefined, { equal: sameValues });
  protected readonly area = signal<Area | undefined>(undefined, { equal: sameValues });
  protected readonly position = signal({ top: 0, left: 0 }, { equal: sameValues });

  constructor() {
    inject(UnpromptedDialogs).trackOpenDialog();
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
    const areaOf = (selector: string) => visibleArea(document.querySelectorAll(selector), viewport);
    const anchor = `[data-tour="${this.step().anchor}"]`;
    const card = this.card().nativeElement;
    const real = areaOf(`${anchor}:not(app-tour-sample *)`);
    this.sampled.set(!real);
    this.sidebar.set(areaOf('app-sidebar .projects, app-compact-sidebar .projects'));
    this.main.set(areaOf('app-main-area'));
    const area = real ?? areaOf(`app-tour-sample ${anchor}`);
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

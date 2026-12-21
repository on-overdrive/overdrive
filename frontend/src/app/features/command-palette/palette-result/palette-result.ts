import { Component, ElementRef, effect, inject, input, output } from '@angular/core';
import { Icon } from '@shared/icon/icon';
import { KeyboardHint } from '@shared/keyboard-hint/keyboard-hint';
import type { PaletteEntry } from '../palette-entries';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** One line of the palette. */
@Component({
  selector: 'app-palette-result',
  imports: [TranslatePipe, Icon, KeyboardHint],
  templateUrl: './palette-result.html',
  styleUrl: './palette-result.css',
})
export class PaletteResult {
  readonly entry = input.required<PaletteEntry>();
  readonly active = input(false);
  readonly chosen = output<void>();
  readonly hovered = output<void>();

  constructor() {
    const host = inject<ElementRef<HTMLElement>>(ElementRef);
    // The keyboard moves the active line out of a long list: keep it in view.
    effect(() => {
      if (this.active()) {
        host.nativeElement.scrollIntoView({ block: 'nearest' });
      }
    });
  }
}

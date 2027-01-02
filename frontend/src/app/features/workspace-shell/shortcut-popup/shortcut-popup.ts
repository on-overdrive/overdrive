import { afterRenderEffect, Component, ElementRef, inject, signal, viewChild } from '@angular/core';
import { ShortcutPopupStore } from '@core/shortcuts/shortcut-popup-store';
import { KeyboardHint } from '@shared/keyboard-hint/keyboard-hint';
import { placePopup } from './popup-placement';

/**
 * The popup with the shortcut of the button under the pointer. It belongs to
 * the window, so no parent of the button cuts it, and it lets the pointer
 * through.
 */
@Component({
  selector: 'app-shortcut-popup',
  imports: [KeyboardHint],
  templateUrl: './shortcut-popup.html',
  styleUrl: './shortcut-popup.css',
})
export class ShortcutPopup {
  protected readonly popups = inject(ShortcutPopupStore);
  private readonly popup = viewChild<ElementRef<HTMLElement>>('popup');
  protected readonly placement = signal({ left: 0, top: 0 });

  constructor() {
    // Its size is known once it is drawn.
    afterRenderEffect(() => {
      const shown = this.popups.shown();
      const popup = this.popup()?.nativeElement;
      if (shown && popup) {
        this.placement.set(
          placePopup(shown.button.getBoundingClientRect(), popup.getBoundingClientRect(), {
            width: window.innerWidth,
            height: window.innerHeight,
          }),
        );
      }
    });
  }
}

import { computed, DestroyRef, Directive, ElementRef, inject, input } from '@angular/core';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { ariaShortcut } from '@core/shortcuts/shortcut-format';
import { ShortcutPopupStore } from '@core/shortcuts/shortcut-popup-store';
import { I18nStore } from './i18n/i18n-store';

/**
 * Shows the shortcut of a button when the pointer rests on it: the one of the
 * command it runs, as the user set it, or a key that does the same outside the
 * commands. The popup takes the place of the native title, which stays when
 * there is no shortcut to show.
 */
@Directive({
  selector: 'button[appShortcutPopup]',
  host: {
    '[attr.title]': 'nativeTitle()',
    '[attr.aria-keyshortcuts]': 'ariaKeys()',
    '(pointerenter)': 'enter($event)',
    '(pointerleave)': 'popups.leave(button)',
  },
})
export class ShortcutPopupTrigger {
  /** The command that does the same as the button; empty for none. */
  readonly command = input('', { alias: 'appShortcutPopup' });
  /** The key that does the same outside the commands, such as Escape. */
  readonly shortcut = input('');
  /** What the shortcut does, when neither the title nor the command says it. */
  readonly action = input('');
  readonly title = input('');

  protected readonly popups = inject(ShortcutPopupStore);
  protected readonly button = inject<ElementRef<HTMLButtonElement>>(ElementRef).nativeElement;
  private readonly registry = inject(CommandRegistry);
  private readonly i18n = inject(I18nStore);

  private readonly content = computed(() => {
    const command = this.command() ? this.registry.findAvailable(this.command()) : undefined;
    const shortcut = command?.shortcut || this.shortcut();
    const action = this.action() || this.title() || this.i18n.t(command?.title ?? '');
    return shortcut ? { action, shortcut } : undefined;
  });
  protected readonly ariaKeys = computed(() => {
    const content = this.content();
    return content ? ariaShortcut(content.shortcut) : null;
  });

  constructor() {
    inject(DestroyRef).onDestroy(() => this.popups.leave(this.button));
  }

  /**
   * Empty rather than absent under the popup, as the title of a parent would
   * show otherwise. A disabled button has no popup: it keeps its title.
   */
  protected nativeTitle(): string | null {
    return this.content() && !this.button.disabled ? '' : this.title() || null;
  }

  protected enter(event: PointerEvent): void {
    const dragging = event.buttons !== 0;
    if (event.pointerType !== 'touch' && !dragging && this.content()) {
      this.popups.enter(this.button, () => this.content());
    }
  }
}

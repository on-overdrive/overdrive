import { Component, ElementRef, inject, input, output } from '@angular/core';
import { UnpromptedDialogs } from '@core/dialogs/unprompted-dialogs';
import { IconButton } from '../icon-button/icon-button';
import { isSaveShortcut } from '../save-shortcut';
import { TranslatePipe } from '../i18n/translate-pipe';

/**
 * A modal panel over a dimmed backdrop. Escape and the close button close it,
 * not a click on the backdrop, so a stray click loses nothing. Ctrl+S presses
 * the footer button marked `data-save`. The content and the footer are
 * projected.
 */
@Component({
  selector: 'app-dialog-frame',
  imports: [TranslatePipe, IconButton],
  host: {
    '(document:keydown.escape)': 'closeOnEscape($event)',
    '(document:keydown)': 'save($event)',
  },
  templateUrl: './dialog-frame.html',
  styleUrl: './dialog-frame.css',
})
export class DialogFrame {
  readonly title = input.required<string>();
  readonly width = input(520);
  readonly closed = output<void>();

  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);

  constructor() {
    inject(UnpromptedDialogs).trackOpenDialog();
  }

  protected save(event: KeyboardEvent): void {
    if (isSaveShortcut(event)) {
      event.preventDefault();
      // A disabled button ignores the click.
      this.host.nativeElement.querySelector<HTMLButtonElement>('button[data-save]')?.click();
    }
  }

  /** Escape already handled, by a menu over the dialog, leaves it open. */
  protected closeOnEscape(event: Event): void {
    if (!event.defaultPrevented) {
      this.closed.emit();
    }
  }
}

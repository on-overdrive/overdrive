import {
  afterNextRender,
  Component,
  ElementRef,
  inject,
  input,
  output,
  viewChild,
} from '@angular/core';
import { UnpromptedDialogs } from '@core/dialogs/unprompted-dialogs';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * An image shown whole over the window; a click or Escape closes it. It opens
 * as a modal dialog, in the top layer: no panel around it, scrolled, clipped
 * or transformed, can cut it, and the image fits the window whatever its size.
 */
@Component({
  selector: 'app-image-preview',
  imports: [Icon, TranslatePipe],
  templateUrl: './image-preview.html',
  styleUrl: './image-preview.css',
})
export class ImagePreview {
  readonly source = input.required<string>();
  readonly closed = output();

  private readonly dialog = viewChild.required<ElementRef<HTMLDialogElement>>('dialog');

  constructor() {
    inject(UnpromptedDialogs).trackOpenDialog();
    afterNextRender(() => {
      const dialog = this.dialog().nativeElement;
      // Test environments without the dialog element show it in place.
      if (typeof dialog.showModal === 'function') {
        dialog.showModal();
      } else {
        dialog.setAttribute('open', '');
      }
    });
  }
}

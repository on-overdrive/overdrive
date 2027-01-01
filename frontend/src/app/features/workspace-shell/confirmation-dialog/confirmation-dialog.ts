import { Component, inject } from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { Autofocus } from '@shared/autofocus';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Asks the pending confirmation of the confirmation store. */
@Component({
  selector: 'app-confirmation-dialog',
  imports: [TranslatePipe, DialogFrame, Autofocus],
  templateUrl: './confirmation-dialog.html',
  styles: `
    p {
      margin: 0;
      color: var(--color-text-muted);
    }
  `,
})
export class ConfirmationDialog {
  protected readonly confirmations = inject(ConfirmationStore);
}

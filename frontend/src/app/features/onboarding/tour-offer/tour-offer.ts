import { Component, inject } from '@angular/core';
import { Autofocus } from '@shared/autofocus';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { TourStore } from '../tour-store';

/** Offers the tour once the first setup is over. */
@Component({
  selector: 'app-tour-offer',
  imports: [Autofocus, DialogFrame, TranslatePipe],
  templateUrl: './tour-offer.html',
  styles: `
    p {
      margin: 0;
      line-height: 1.5;
    }
    .later {
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
  `,
})
export class TourOffer {
  protected readonly tour = inject(TourStore);
}

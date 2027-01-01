import { Component, inject } from '@angular/core';
import { FontSizeStore } from '@core/theme/font-size-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';

/** Makes the texts of the interface and of the terminals larger or smaller. */
@Component({
  selector: 'app-font-size-card',
  imports: [TranslatePipe, IconButton],
  templateUrl: './font-size-card.html',
  styleUrls: ['../settings-card.css', './font-size-card.css'],
})
export class FontSizeCard {
  protected readonly fontSize = inject(FontSizeStore);
}

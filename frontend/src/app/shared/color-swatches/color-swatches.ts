import { Component, model } from '@angular/core';
import { AVATAR_PALETTE } from '../avatar-colors';
import { TranslatePipe } from '../i18n/translate-pipe';

/** The palette of avatar colors, plus a picker for any other color. */
@Component({
  selector: 'app-color-swatches',
  imports: [TranslatePipe],
  templateUrl: './color-swatches.html',
  styleUrl: './color-swatches.css',
})
export class ColorSwatches {
  readonly color = model.required<string>();
  protected readonly palette = AVATAR_PALETTE;
}

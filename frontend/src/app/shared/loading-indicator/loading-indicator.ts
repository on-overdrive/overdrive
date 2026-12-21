import { Component, input } from '@angular/core';
import { TranslatePipe } from '../i18n/translate-pipe';

/** Centered spinner shown while an area reads what it shows. */
@Component({
  selector: 'app-loading-indicator',
  imports: [TranslatePipe],
  host: { role: 'status' },
  template: `
    <span class="spinner"></span>
    <span class="label">{{ label() | t }}</span>
  `,
  styleUrl: './loading-indicator.css',
})
export class LoadingIndicator {
  readonly label = input('Loading…');
}

import { Component, input, output } from '@angular/core';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** An image shown whole over the window; a click or Escape closes it. */
@Component({
  selector: 'app-image-preview',
  imports: [Icon, TranslatePipe],
  host: { '(document:keydown.escape)': 'closed.emit()' },
  template: `
    <div class="backdrop" (click)="closed.emit()">
      <img [src]="source()" [alt]="'Image' | t" />
      <button type="button" class="close" [attr.aria-label]="'Close' | t">
        <app-icon name="close" [size]="16" />
      </button>
    </div>
  `,
  styleUrl: './image-preview.css',
})
export class ImagePreview {
  readonly source = input.required<string>();
  readonly closed = output();
}

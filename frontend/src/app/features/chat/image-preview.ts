import { Component, input, output } from '@angular/core';
import { Icon } from '@shared/icon';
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
  styles: `
    .backdrop {
      position: fixed;
      inset: 0;
      z-index: 100;
      display: flex;
      align-items: center;
      justify-content: center;
      padding: var(--space-8);
      background: rgb(0 0 0 / 0.75);
      cursor: zoom-out;
    }
    img {
      max-width: 100%;
      max-height: 100%;
      border-radius: var(--radius-md);
      box-shadow: 0 16px 48px rgb(0 0 0 / 0.5);
    }
    .close {
      position: absolute;
      top: var(--space-6);
      right: var(--space-6);
      display: inline-flex;
      padding: var(--space-3);
      border: none;
      border-radius: 50%;
      background: rgb(255 255 255 / 0.12);
      color: #fff;
      cursor: pointer;
    }
  `,
})
export class ImagePreview {
  readonly source = input.required<string>();
  readonly closed = output();
}

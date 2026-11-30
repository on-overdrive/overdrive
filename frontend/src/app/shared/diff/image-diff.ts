import { Component, input } from '@angular/core';
import type { ImageVersions } from '@backend/features/diffs';
import { TranslatePipe } from '../i18n/translate-pipe';

/** A changed image, before and after, side by side. */
@Component({
  selector: 'app-image-diff',
  imports: [TranslatePipe],
  template: `
    @if (versions().before) {
      <figure class="before">
        <img [src]="versions().before" [alt]="'Before' | t" />
        <figcaption>{{ 'Before' | t }}</figcaption>
      </figure>
    }
    @if (versions().after) {
      <figure class="after">
        <img [src]="versions().after" [alt]="'After' | t" />
        <figcaption>{{ 'After' | t }}</figcaption>
      </figure>
    }
    @if (!versions().before && !versions().after) {
      <p class="note">{{ 'No preview available' | t }}</p>
    }
  `,
  styleUrl: './image-diff.css',
})
export class ImageDiff {
  readonly versions = input.required<ImageVersions>();
}

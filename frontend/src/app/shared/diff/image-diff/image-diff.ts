import { Component, input } from '@angular/core';
import type { ImageVersions } from '@backend/features/diffs';
import { TranslatePipe } from '../../i18n/translate-pipe';

/** A changed image, before and after, side by side. */
@Component({
  selector: 'app-image-diff',
  imports: [TranslatePipe],
  templateUrl: './image-diff.html',
  styleUrl: './image-diff.css',
})
export class ImageDiff {
  readonly versions = input.required<ImageVersions>();
}

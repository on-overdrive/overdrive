import { Component, inject } from '@angular/core';
import { MotionStore, type MotionPreference } from '@core/theme/motion-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';

const MOTION_OPTIONS: SegmentOption<MotionPreference>[] = [
  { value: 'system', label: 'System' },
  { value: 'on', label: 'On' },
  { value: 'off', label: 'Off' },
];

/** Turns the animations of the interface on or off. */
@Component({
  selector: 'app-motion-card',
  imports: [TranslatePipe, SegmentedControl],
  templateUrl: './motion-card.html',
  styleUrl: '../settings-card.css',
  styles: `
    :host {
      display: block;
    }
  `,
})
export class MotionCard {
  protected readonly motion = inject(MotionStore);
  protected readonly options = MOTION_OPTIONS;
}

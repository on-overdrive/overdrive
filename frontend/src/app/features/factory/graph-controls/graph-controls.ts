import { Component, computed, input, output } from '@angular/core';
import { IconButton } from '@shared/icon-button/icon-button';
import { MAXIMUM_SCALE, MINIMUM_SCALE } from '../graph-viewport';

/** How much a press on a button changes the scale. */
const SCALE_STEP = 1.25;

/** The buttons to zoom and to center the graph again. */
@Component({
  selector: 'app-graph-controls',
  imports: [IconButton],
  templateUrl: './graph-controls.html',
  styleUrl: './graph-controls.css',
})
export class GraphControls {
  readonly scale = input.required<number>();
  readonly scaled = output<number>();
  readonly recentered = output();

  protected readonly step = SCALE_STEP;
  protected readonly minimum = MINIMUM_SCALE;
  protected readonly maximum = MAXIMUM_SCALE;
  protected readonly percentage = computed(() => `${Math.round(this.scale() * 100)}%`);
}

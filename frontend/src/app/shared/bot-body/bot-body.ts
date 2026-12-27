import { Component, computed, input } from '@angular/core';
import { isCreature } from '../bot-avatar-parts';

/** A hexagon with rounded corners, in the same space as the other shapes. */
const HEXAGON_PATH = roundedPolygon(
  [
    [32, 14],
    [53, 26],
    [53, 50],
    [32, 62],
    [11, 50],
    [11, 26],
  ],
  5,
);

function roundedPolygon(points: number[][], radius: number): string {
  const along = ([fromX, fromY]: number[], [toX, toY]: number[]): string => {
    const length = Math.hypot(toX - fromX, toY - fromY);
    const share = radius / length;
    return `${(fromX + (toX - fromX) * share).toFixed(2)} ${(fromY + (toY - fromY) * share).toFixed(2)}`;
  };
  return (
    points
      .map((point, position) => {
        const before = points[(position + points.length - 1) % points.length];
        const after = points[(position + 1) % points.length];
        return `${position === 0 ? 'M' : 'L'}${along(point, before)} Q${point[0]} ${point[1]} ${along(point, after)}`;
      })
      .join(' ') + ' Z'
  );
}

/** The body of a bot: a jelly with a darker rim, or a creature without one. */
@Component({
  selector: 'svg:g[appBotBody]',
  templateUrl: './bot-body.html',
  host: {
    '[attr.fill]': 'paint()',
    '[style.stroke]': 'outline()',
    'stroke-width': '1.6',
    'stroke-linejoin': 'round',
  },
})
export class BotBody {
  readonly shape = input.required<string>();
  /** The paint of the body, and the plain color of its tail. */
  readonly paint = input.required<string>();
  readonly tail = input.required<string>();
  readonly rim = input.required<string>();
  /** The light edge of an egg. */
  readonly light = input.required<string>();

  protected readonly hexagonPath = HEXAGON_PATH;
  protected readonly outline = computed(() => {
    if (this.shape() === 'egg') {
      return this.light();
    }
    return isCreature(this.shape()) ? 'none' : this.rim();
  });
}

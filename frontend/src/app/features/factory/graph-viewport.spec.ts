import { describe, expect, it } from 'vitest';
import type { StageBox } from './graph-geometry';
import { centered, MAXIMUM_SCALE, MINIMUM_SCALE, scaledAround, toGraph } from './graph-viewport';

const box = (x: number, y: number): StageBox => ({ id: `${x} ${y}`, x, y, height: 98 });

describe('the viewport of the graph', () => {
  it('puts a small graph in the middle at its own size', () => {
    const viewport = centered([box(30, 40), box(30, 400)], { width: 1000, height: 800 });
    expect(viewport).toEqual({ x: 360, y: 131, scale: 1 });
    expect(toGraph(viewport, { x: 500, y: 400 })).toEqual({ x: 140, y: 269 });
  });

  it('makes a large graph smaller until it fits, even with stages before the origin', () => {
    const size = { width: 1000, height: 800 };
    const viewport = centered([box(-400, 0), box(1220, 0)], size);
    expect(viewport.scale).toBe(0.5);
    expect(-400 * viewport.scale + viewport.x).toBe(40);
    expect(centered([box(0, 0), box(90000, 0)], size).scale).toBe(MINIMUM_SCALE);
  });

  it('keeps the place under the pointer when the scale changes, within limits', () => {
    const viewport = { x: 50, y: -20, scale: 1 };
    const pointer = { x: 300, y: 200 };
    const closer = scaledAround(viewport, pointer, 1.6);
    expect(closer.scale).toBe(1.6);
    expect(toGraph(closer, pointer).x).toBeCloseTo(250);
    expect(toGraph(closer, pointer).y).toBeCloseTo(220);
    expect(scaledAround(viewport, pointer, 50).scale).toBe(MAXIMUM_SCALE);
    expect(scaledAround(viewport, pointer, 0).scale).toBe(MINIMUM_SCALE);
  });
});

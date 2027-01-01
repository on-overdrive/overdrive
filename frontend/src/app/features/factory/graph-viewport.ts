import { STAGE_WIDTH, type Point, type StageBox } from './graph-geometry';

export const MINIMUM_SCALE = 0.25;
export const MAXIMUM_SCALE = 2;
/** Room left around the graph when it is centered, in pixels of the screen. */
const CENTERING_MARGIN = 40;

/** Room for the message box over the bottom of the graph, in pixels of the screen. */
export const MESSAGE_BOX_ROOM = 130;

/** What shows of the graph: where its origin is on screen, and its scale. */
export interface Viewport extends Point {
  scale: number;
}

export interface Size {
  width: number;
  height: number;
}

/** Shows the whole graph in the middle, made smaller when it is too large but never larger. */
export function centered(boxes: readonly StageBox[], size: Size): Viewport {
  if (boxes.length === 0 || size.width === 0 || size.height === 0) {
    return { x: 0, y: 0, scale: 1 };
  }
  const left = Math.min(...boxes.map((box) => box.x));
  const top = Math.min(...boxes.map((box) => box.y));
  const width = Math.max(...boxes.map((box) => box.x + STAGE_WIDTH)) - left;
  const height = Math.max(...boxes.map((box) => box.y + box.height)) - top;
  const scale = Math.max(
    MINIMUM_SCALE,
    Math.min(
      1,
      (size.width - 2 * CENTERING_MARGIN) / width,
      (size.height - 2 * CENTERING_MARGIN) / height,
    ),
  );
  return {
    x: size.width / 2 - (left + width / 2) * scale,
    y: size.height / 2 - (top + height / 2) * scale,
    scale,
  };
}

/** Changes the scale around a point of the screen, which keeps showing the same place. */
export function scaledAround(viewport: Viewport, point: Point, wanted: number): Viewport {
  const scale = Math.min(MAXIMUM_SCALE, Math.max(MINIMUM_SCALE, wanted));
  const place = toGraph(viewport, point);
  return { x: point.x - place.x * scale, y: point.y - place.y * scale, scale };
}

/** The place of the graph under a point of the screen. */
export function toGraph(viewport: Viewport, point: Point): Point {
  return {
    x: (point.x - viewport.x) / viewport.scale,
    y: (point.y - viewport.y) / viewport.scale,
  };
}

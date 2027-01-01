import type { Link, Stage } from '@backend/features/workflows';

/** Width of a stage, in pixels. */
export const STAGE_WIDTH = 220;
/** Height of a stage with one row of tasks, in pixels. */
export const STAGE_HEIGHT = 98;
/** Places for tasks on a row of a stage, and the height each further row adds. */
const PLACES_PER_ROW = 6;
/** Places of a task that shows how far its tests are; three of them fill a row. */
const PLACES_WITH_TESTS = 2;
const TASK_ROW_HEIGHT = 32;
/** How far under the top of a stage the links reach its sides. */
const SIDE_ANCHOR = 49;
/** Half the space between two links that join the same stages both ways. */
const PAIR_OFFSET = 12;
const ARROW_LENGTH = 6;
const ARROW_HALF_WIDTH = 4;

export interface Point {
  x: number;
  y: number;
}

/** How far an arrow key moves a stage, in pixels. */
const KEYBOARD_STEP = 20;
/** Where each arrow key moves a stage. */
export const ARROW_STEPS: Record<string, Point> = {
  ArrowLeft: { x: -KEYBOARD_STEP, y: 0 },
  ArrowRight: { x: KEYBOARD_STEP, y: 0 },
  ArrowUp: { x: 0, y: -KEYBOARD_STEP },
  ArrowDown: { x: 0, y: KEYBOARD_STEP },
};

/** A stage as a rectangle of the graph. */
export interface StageBox extends Point {
  id: string;
  height: number;
}

/** The condition of a link and where it shows, next to the middle of the link. */
export interface LinkLabel extends Point {
  text: string;
  side: 'before' | 'after' | 'above' | 'below';
}

export interface LinkDrawing {
  /** Every link with its arrow, as one path of an SVG. */
  path: string;
  /** The curve of each link alone, to point at it, and its middle. */
  curves: { link: Link; path: string; middle: Point }[];
  labels: LinkLabel[];
}

/** The places tasks take in their stage, those with tests first: each row is then full. */
export function placesOf(tasks: readonly { tests?: unknown }[]): number {
  return tasks.reduce((places, { tests }) => places + (tests ? PLACES_WITH_TESTS : 1), 0);
}

export function stageBox(stage: Stage, places: number): StageBox {
  const rows = Math.max(1, Math.ceil(places / PLACES_PER_ROW));
  return {
    id: stage.id,
    x: stage.x,
    y: stage.y,
    height: STAGE_HEIGHT + (rows - 1) * TASK_ROW_HEIGHT,
  };
}

/** Where a stage goes when moved, in whole pixels: the graph has no edges. */
export function movedBy(point: Point, offset: Point): Point {
  return { x: Math.round(point.x + offset.x), y: Math.round(point.y + offset.y) };
}

export function stageAt(boxes: readonly StageBox[], point: Point): string | undefined {
  // The last one drawn is on top.
  return [...boxes]
    .reverse()
    .find(
      (box) =>
        point.x >= box.x &&
        point.x <= box.x + STAGE_WIDTH &&
        point.y >= box.y &&
        point.y <= box.y + box.height,
    )?.id;
}

/**
 * Draws the links as curves: from the bottom to the top of stages one above
 * the other, else from side to side. Two links joining the same stages both
 * ways run side by side.
 */
export function drawLinks(links: readonly Link[], boxes: readonly StageBox[]): LinkDrawing {
  const labels: LinkLabel[] = [];
  const paths: string[] = [];
  const curves: LinkDrawing['curves'] = [];
  for (const link of links) {
    const fromIndex = boxes.findIndex((box) => box.id === link.fromStageId);
    const toIndex = boxes.findIndex((box) => box.id === link.toStageId);
    if (fromIndex < 0 || toIndex < 0 || fromIndex === toIndex) {
      continue;
    }
    const from = boxes[fromIndex];
    const to = boxes[toIndex];
    const paired = links.some(
      (other) => other.fromStageId === link.toStageId && other.toStageId === link.fromStageId,
    );
    const offset = paired ? pairOffset(fromIndex, toIndex) : 0;
    const { start, end, middle, vertical, forward } = linkRoute(from, to, offset);
    const line = curve(start, end, middle, vertical);
    curves.push({ link, path: line, middle });
    paths.push(line + arrow(end, vertical, forward));
    if (link.condition) {
      labels.push({
        ...middle,
        text: link.condition,
        side: vertical ? (offset < 0 ? 'before' : 'after') : offset > 0 ? 'below' : 'above',
      });
    }
  }
  return { path: paths.join(''), curves, labels };
}

/** Where a link leaves a stage and reaches another, and the way it takes. */
export interface LinkRoute {
  start: Point;
  end: Point;
  middle: Point;
  vertical: boolean;
  /** Whether it goes down or to the right. */
  forward: boolean;
}

/** How far from the middle of their sides a link of two stages joined both ways goes. */
export function pairOffset(fromIndex: number, toIndex: number): number {
  return fromIndex < toIndex ? -PAIR_OFFSET : PAIR_OFFSET;
}

export function linkRoute(from: StageBox, to: StageBox, offset: number): LinkRoute {
  const vertical = isVertical(from, to);
  const forward = vertical ? to.y > from.y : to.x > from.x;
  const start = anchor(from, vertical, forward, offset);
  const end = anchor(to, vertical, !forward, offset);
  const middle = { x: (start.x + end.x) / 2, y: (start.y + end.y) / 2 };
  return { start, end, middle, vertical, forward };
}

/** Points along the curve of a link, from its start to its end, at the given parts of it. */
export function pointsAlong(route: LinkRoute, parts: readonly number[]): Point[] {
  const { start, end, middle, vertical } = route;
  return parts.map((after) => {
    const before = 1 - after;
    // The ends of the curve hold it on one axis, and its middle on the other.
    const near = before * before * (before + 3 * after);
    const eased = near * (vertical ? start.x : start.y) + (1 - near) * (vertical ? end.x : end.y);
    const held = 3 * before * after;
    const steady =
      before ** 3 * (vertical ? start.y : start.x) +
      held * (vertical ? middle.y : middle.x) +
      after ** 3 * (vertical ? end.y : end.x);
    return vertical ? { x: eased, y: steady } : { x: steady, y: eased };
  });
}

/** Whether a link between two stages goes from one over the other, rather than from side to side. */
export function isVertical(from: StageBox, to: StageBox): boolean {
  return to.y >= from.y + from.height || to.y + to.height <= from.y;
}

/** Draws the link the pointer pulls out of a stage. */
export function drawPulledLink(from: StageBox, pointer: Point): string {
  const vertical = pointer.y >= from.y + from.height || pointer.y <= from.y;
  const forward = vertical ? pointer.y > from.y : pointer.x > from.x + STAGE_WIDTH / 2;
  const start = anchor(from, vertical, forward, 0);
  const middle = { x: (start.x + pointer.x) / 2, y: (start.y + pointer.y) / 2 };
  return curve(start, pointer, middle, vertical) + arrow(pointer, vertical, forward);
}

/** Where a link touches a stage: its far side, the bottom or the right, or the near one. */
function anchor(box: StageBox, vertical: boolean, far: boolean, offset: number): Point {
  return vertical
    ? { x: box.x + STAGE_WIDTH / 2 + offset, y: far ? box.y + box.height : box.y }
    : { x: far ? box.x + STAGE_WIDTH : box.x, y: box.y + SIDE_ANCHOR + offset };
}

function curve(start: Point, end: Point, middle: Point, vertical: boolean): string {
  const controls = vertical
    ? `${start.x} ${middle.y} ${end.x} ${middle.y}`
    : `${middle.x} ${start.y} ${middle.x} ${end.y}`;
  return `M${start.x} ${start.y}C${controls} ${end.x} ${end.y}`;
}

function arrow(tip: Point, vertical: boolean, forward: boolean): string {
  const back = forward ? -ARROW_LENGTH : ARROW_LENGTH;
  const [left, right] = vertical
    ? [
        { x: tip.x - ARROW_HALF_WIDTH, y: tip.y + back },
        { x: tip.x + ARROW_HALF_WIDTH, y: tip.y + back },
      ]
    : [
        { x: tip.x + back, y: tip.y - ARROW_HALF_WIDTH },
        { x: tip.x + back, y: tip.y + ARROW_HALF_WIDTH },
      ];
  return `M${left.x} ${left.y}L${tip.x} ${tip.y}L${right.x} ${right.y}`;
}

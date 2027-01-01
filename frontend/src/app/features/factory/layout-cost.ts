import {
  linkRoute,
  pairOffset,
  pointsAlong,
  STAGE_WIDTH,
  type Point,
  type StageBox,
} from './graph-geometry';

/** A link between two boxes, by their position in the list. */
export interface LayoutLink {
  from: number;
  to: number;
  /** Whether another link joins the same boxes the other way. */
  paired: boolean;
  /** Whether it returns to a stage the work comes from. */
  back: boolean;
  condition: string;
}

/** What makes a graph hard to read, and the room it takes. */
export interface LayoutMeasure {
  /** Links that go behind a stage they do not join. */
  hidden: number;
  /** Times two links cross. */
  crossings: number;
  width: number;
  height: number;
}

/** Each fault outweighs any gain on those after it. */
const HIDDEN_COST = 100_000;
const CROSSING_COST = 20_000;
/** A condition written between two stages too close for it. */
const CRAMPED_COST = 2_000;
/** Going up or to the left, against the reading, only settles between layouts as compact. */
const UPWARD_COST = 10;
const LEFTWARD_COST = 5;
const LENGTH_COST = 0.05;
/** The shape of the window the graph is seen in, its width for its height. */
const VIEW_RATIO = 1.5;

/** The parts of a curve it is looked at, as so many segments. */
const CURVE_PARTS = Array.from({ length: 11 }, (_, index) => index / 10);
/** The room kept between a link and the stages it passes by, in pixels. */
const STAGE_MARGIN = 6;
const CHARACTER_WIDTH = 7;

interface Curve {
  points: Point[];
  left: number;
  right: number;
  top: number;
  bottom: number;
}

/**
 * What a placement costs: the lower, the better. One that costs more than the
 * limit is not looked at any further, and gives only a part of its cost.
 */
export function layoutCost(
  boxes: readonly StageBox[],
  links: readonly LayoutLink[],
  limit = Infinity,
): number {
  const { width, height } = sizeOf(boxes);
  // The room it takes in the window, then the room it takes alone.
  let cost = Math.max(width / VIEW_RATIO, height) + 0.1 * Math.sqrt(width * height);
  for (const link of links) {
    const from = boxes[link.from];
    const to = boxes[link.to];
    const down = link.back ? from.y - to.y : to.y - from.y;
    const right = link.back ? from.x - to.x : to.x - from.x;
    // The reading starts at the input, the last box.
    const weight = link.from === boxes.length - 1 ? 2 : 1;
    cost += down < 0 ? weight * UPWARD_COST : 0;
    cost += right < 0 ? weight * LEFTWARD_COST : 0;
    cost += LENGTH_COST * (Math.abs(right) + Math.abs(down));
    const room = Math.abs(right) - STAGE_WIDTH;
    if (down === 0 && link.condition.length * CHARACTER_WIDTH > room) {
      cost += CRAMPED_COST;
    }
  }
  const curves: Curve[] = [];
  for (const link of links) {
    if (cost > limit) {
      return cost;
    }
    const curve = curveOf(boxes, link);
    cost += HIDDEN_COST * hiddenBy(boxes, link, curve);
    for (const other of curves) {
      cost += CROSSING_COST * crossingsOf(curve, other);
    }
    curves.push(curve);
  }
  return cost;
}

export function measureLayout(
  boxes: readonly StageBox[],
  links: readonly LayoutLink[],
): LayoutMeasure {
  const curves = links.map((link) => curveOf(boxes, link));
  const sum = (values: number[]) => values.reduce((total, value) => total + value, 0);
  return {
    ...sizeOf(boxes),
    hidden: sum(links.map((link, index) => hiddenBy(boxes, link, curves[index]))),
    crossings: sum(
      curves.flatMap((curve, index) =>
        curves.slice(index + 1).map((other) => crossingsOf(curve, other)),
      ),
    ),
  };
}

function sizeOf(boxes: readonly StageBox[]): { width: number; height: number } {
  let [left, top, right, bottom] = [Infinity, Infinity, -Infinity, -Infinity];
  for (const box of boxes) {
    left = Math.min(left, box.x);
    top = Math.min(top, box.y);
    right = Math.max(right, box.x + STAGE_WIDTH);
    bottom = Math.max(bottom, box.y + box.height);
  }
  return { width: right - left, height: bottom - top };
}

/** How many stages a link goes behind, among those it does not join. */
function hiddenBy(boxes: readonly StageBox[], { from, to }: LayoutLink, curve: Curve): number {
  let count = 0;
  boxes.forEach((box, position) => {
    count += position !== from && position !== to && goesBehind(curve, box) ? 1 : 0;
  });
  return count;
}

function curveOf(boxes: readonly StageBox[], { from, to, paired }: LayoutLink): Curve {
  const offset = paired ? pairOffset(from, to) : 0;
  const route = linkRoute(boxes[from], boxes[to], offset);
  const { start, end } = route;
  return {
    points: pointsAlong(route, CURVE_PARTS),
    // The curve stays between its ends.
    left: Math.min(start.x, end.x),
    right: Math.max(start.x, end.x),
    top: Math.min(start.y, end.y),
    bottom: Math.max(start.y, end.y),
  };
}

function goesBehind(curve: Curve, box: StageBox): boolean {
  const left = box.x - STAGE_MARGIN;
  const right = box.x + STAGE_WIDTH + STAGE_MARGIN;
  const top = box.y - STAGE_MARGIN;
  const bottom = box.y + box.height + STAGE_MARGIN;
  if (curve.right < left || curve.left > right || curve.bottom < top || curve.top > bottom) {
    return false;
  }
  const corners = [
    { x: left, y: top },
    { x: right, y: top },
    { x: right, y: bottom },
    { x: left, y: bottom },
  ];
  return curve.points.some((point, index) => {
    const inside = point.x > left && point.x < right && point.y > top && point.y < bottom;
    const next = curve.points[index + 1];
    return (
      inside ||
      (next !== undefined &&
        (cross(point, next, corners[0], corners[2]) || cross(point, next, corners[1], corners[3])))
    );
  });
}

function crossingsOf(one: Curve, other: Curve): number {
  if (
    one.right < other.left ||
    one.left > other.right ||
    one.bottom < other.top ||
    one.top > other.bottom
  ) {
    return 0;
  }
  let count = 0;
  for (let index = 1; index < one.points.length; index++) {
    for (let position = 1; position < other.points.length; position++) {
      const [start, end] = [one.points[index - 1], one.points[index]];
      count += cross(start, end, other.points[position - 1], other.points[position]) ? 1 : 0;
    }
  }
  return count;
}

/** Whether two segments cross; those that only touch, as links of a same stage do, do not. */
function cross(a: Point, b: Point, c: Point, d: Point): boolean {
  return side(a, b, c) * side(a, b, d) < 0 && side(c, d, a) * side(c, d, b) < 0;
}

function side(a: Point, b: Point, point: Point): number {
  return (b.x - a.x) * (point.y - a.y) - (b.y - a.y) * (point.x - a.x);
}

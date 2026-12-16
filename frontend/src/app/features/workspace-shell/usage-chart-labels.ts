/** A label under the chart, in the units of its drawing. */
export interface AxisLabel {
  x: number;
  anchor: 'start' | 'middle' | 'end';
  text: string;
}

/** About how wide a character of the axis is drawn, on the safe side. */
const CHARACTER_WIDTH = 6;
/** The least space between two labels. */
const LABEL_GAP = 6;

/**
 * The start and the reset of a window, with "now" between them when it has
 * the room: near either one, it would be drawn over it.
 */
export function axisLabelsOf(start: AxisLabel, now: AxisLabel, end: AxisLabel): AxisLabel[] {
  const halfOfNow = (now.text.length * CHARACTER_WIDTH) / 2;
  const left = start.x + start.text.length * CHARACTER_WIDTH + LABEL_GAP;
  const right = end.x - end.text.length * CHARACTER_WIDTH - LABEL_GAP;
  const fits = now.x - halfOfNow >= left && now.x + halfOfNow <= right;
  return fits ? [start, now, end] : [start, end];
}

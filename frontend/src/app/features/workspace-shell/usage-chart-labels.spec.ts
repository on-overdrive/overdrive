import { describe, expect, it } from 'vitest';
import { axisLabelsOf, type AxisLabel } from './usage-chart-labels';

const start: AxisLabel = { x: 34, anchor: 'start', text: '06:00 PM' };
const end: AxisLabel = { x: 348, anchor: 'end', text: '11:00 PM' };
const textsWithNowAt = (x: number) =>
  axisLabelsOf(start, { x, anchor: 'middle', text: 'now' }, end).map((label) => label.text);

describe('axisLabelsOf', () => {
  it('shows now between the start and the reset', () => {
    expect(textsWithNowAt(190)).toEqual(['06:00 PM', 'now', '11:00 PM']);
  });

  it('leaves now out where it would cover the reset or the start', () => {
    expect(textsWithNowAt(338)).toEqual(['06:00 PM', '11:00 PM']);
    expect(textsWithNowAt(300)).toEqual(['06:00 PM', '11:00 PM']);
    expect(textsWithNowAt(40)).toEqual(['06:00 PM', '11:00 PM']);
  });
});

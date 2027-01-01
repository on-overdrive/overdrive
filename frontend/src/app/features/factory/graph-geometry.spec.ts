import { describe, expect, it } from 'vitest';
import type { Link, Stage } from '@backend/features/workflows';
import { drawLinks, drawPulledLink, movedBy, placesOf, stageAt, stageBox } from './graph-geometry';

const box = (id: string, x: number, y: number, taskCount = 0) =>
  stageBox({ id, x, y } as Stage, taskCount);
const link = (fromStageId: string, toStageId: string, condition = ''): Link => ({
  fromStageId,
  toStageId,
  condition,
});

describe('the geometry of the graph', () => {
  it('makes a stage taller for each row of tasks', () => {
    expect([0, 6, 7, 13].map((count) => box('a', 0, 0, count).height)).toEqual([98, 98, 130, 162]);
  });

  it('gives two places to a task that shows its tests', () => {
    expect(placesOf([{ tests: {} }, {}, {}])).toBe(4);
    expect(placesOf([])).toBe(0);
  });

  it('joins stages one above the other by their bottom and top', () => {
    const { path } = drawLinks([link('a', 'b')], [box('a', 0, 0), box('b', 0, 200)]);
    expect(path).toBe('M110 98C110 149 110 149 110 200M106 194L110 200L114 194');
  });

  it('joins stages side by side by their sides, in both directions', () => {
    const boxes = [box('a', 0, 0), box('b', 300, 20)];
    expect(drawLinks([link('a', 'b')], boxes).path).toMatch(/^M220 49C.* 300 69M294 65L300 69/);
    expect(drawLinks([link('b', 'a')], boxes).path).toMatch(/^M300 69C.* 220 49M226 45L220 49/);
  });

  it('keeps links both ways, and their conditions, apart', () => {
    const { path, labels } = drawLinks(
      [link('a', 'b', 'ready'), link('b', 'a', 'changes')],
      [box('a', 0, 0), box('b', 0, 200)],
    );
    expect(path).toContain('M98 98');
    expect(path).toContain('M122 200');
    expect(labels.map((label) => [label.text, label.side])).toEqual([
      ['ready', 'before'],
      ['changes', 'after'],
    ]);
  });

  it('draws the link pulled out of a stage up to the pointer', () => {
    const from = box('a', 0, 0);
    expect(drawPulledLink(from, { x: 110, y: 200 })).toMatch(/^M110 98C.* 110 200M/);
    expect(drawPulledLink(from, { x: 300, y: 50 })).toMatch(/^M220 49C.* 300 50M/);
    expect(drawPulledLink(from, { x: -80, y: 50 })).toMatch(/^M0 49C.* -80 50M/);
  });

  it('leaves out a link to a missing stage or to itself', () => {
    expect(drawLinks([link('a', 'gone'), link('a', 'a')], [box('a', 0, 0)]).path).toBe('');
  });

  it('finds the stage under the pointer, the top one first', () => {
    const boxes = [box('under', 0, 0), box('over', 100, 50)];
    expect(stageAt(boxes, { x: 150, y: 80 })).toBe('over');
    expect(stageAt(boxes, { x: 10, y: 10 })).toBe('under');
    expect(stageAt(boxes, { x: 900, y: 10 })).toBeUndefined();
  });

  it('moves a stage anywhere, in whole pixels', () => {
    expect(movedBy({ x: 10, y: 50 }, { x: -50, y: 5.4 })).toEqual({ x: -40, y: 55 });
  });
});

import { describe, expect, it } from 'vitest';
import { InputSource, type Workflow } from '@backend/features/workflows';
import { entryStage } from './factory-task';
import { measureLayout } from './layout-cost';
import { withLink } from './workflow-edits';
import { inputOf, withInput } from './workflow-input';
import { arranged, layoutLinks, withPlacesOf } from './workflow-layout';
import { workflowFrom, WORKFLOW_TEMPLATES } from './workflow-templates';

const template = (index: number) => workflowFrom(WORKFLOW_TEMPLATES[index], (text) => text);
const simple = template(0);
const height = () => 98;
const places = (workflow: Workflow) =>
  Object.fromEntries(workflow.stages!.map(({ id, x, y }) => [id, [x, y]]));
const link = (fromStageId: string, toStageId: string) => ({
  fromStageId,
  toStageId,
  condition: '',
});

function measured(workflow: Workflow) {
  const boxes = [...workflow.stages!, inputOf(workflow)].map(({ x, y }) => ({
    id: '',
    x,
    y,
    height: 98,
  }));
  return measureLayout(boxes, layoutLinks(workflow, entryStage(workflow)!.id));
}

/** A workflow of stages named by their number, the first one for new tasks. */
function graph(count: number, links: [number, number][]): Workflow {
  const [first, other] = simple.stages!;
  const stages = Array.from({ length: count }, (_, index) => ({
    ...(index === 0 ? first : other),
    id: `${index}`,
  }));
  return { ...simple, stages, links: links.map(([from, to]) => link(`${from}`, `${to}`)) };
}
const chain = (count: number) =>
  Array.from({ length: count - 1 }, (_, index): [number, number] => [index, index + 1]);

describe('arranged', () => {
  it.each([
    ['Simple', simple, 530, 278],
    ['Plan first', template(1), 840, 458],
    ['Bug fix', template(2), 530, 458],
    ['Custom', template(3), 220, 278],
    ['a fork', graph(6, [...chain(2), [0, 2], [0, 3], [1, 4], [2, 4], [3, 4], [4, 5]]), 840, 458],
    ['ways back', graph(8, [...chain(8), [3, 1], [6, 4], [7, 0]]), 840, 458],
  ])('takes little room for %s, without any link crossed or hidden', (_name, workflow, ...size) => {
    const { hidden, crossings, width, height: tall } = measured(arranged(workflow, height));
    expect([hidden, crossings]).toEqual([0, 0]);
    expect(width).toBeLessThanOrEqual(size[0]);
    expect(tall).toBeLessThanOrEqual(size[1]);
  });

  it('needs no help for the templates', () => {
    for (const index of [0, 1, 2, 3]) {
      const { hidden, crossings } = measured(template(index));
      expect([hidden, crossings], template(index).name).toEqual([0, 0]);
    }
  });

  it('crosses links only when it cannot be avoided', () => {
    const every = [0, 1, 2, 3, 4].flatMap((from) =>
      [0, 1, 2, 3, 4].filter((to) => to > from).map((to): [number, number] => [from, to]),
    );
    const { hidden, crossings } = measured(arranged(graph(5, every), height));
    expect(hidden).toBe(0);
    expect(crossings).toBeGreaterThan(0);
    expect(crossings).toBeLessThanOrEqual(3);
  });

  it('keeps the stage new tasks enter by in place, and gives the same layout each time', () => {
    const once = arranged(template(1), height);
    expect(places(once)['build']).toEqual(places(template(1))['build']);
    expect(arranged(once, height)).toEqual(once);
  });

  it('gives a tall stage its room', () => {
    const tall = arranged(simple, (stage) => (stage.id === 'build' ? 200 : 98));
    const build = tall.stages![0];
    for (const other of tall.stages!.slice(1)) {
      expect(other.x !== build.x || other.y >= build.y + 200 || other.y + 98 <= build.y).toBe(true);
    }
  });

  it('leaves room for a condition between two stages', () => {
    const condition = 'when every test of the project passes';
    const { build, review } = places(
      arranged(withLink(simple, { ...link('build', 'review'), condition }), height),
    );
    expect(review[1]).not.toBe(build[1]);
  });

  it('places the input too, with its source', () => {
    const moved = withInput(simple, { source: InputSource.InputJira, x: 900, y: 900 });
    const { input } = arranged(moved, height);
    expect(input!.source).toBe(InputSource.InputJira);
    expect(input).not.toMatchObject({ x: 900, y: 900 });
  });

  it('never puts two stages at the same place, linked or not', () => {
    const all = Object.values(places(arranged(graph(7, [...chain(3), [2, 0], [3, 3]]), height)));
    expect(new Set(all.map(String)).size).toBe(7);
  });
});

describe('withPlacesOf', () => {
  it('takes the places only', () => {
    const renamed = { ...arranged(template(1), height), name: 'Renamed' };
    const back = withPlacesOf(renamed, template(1));
    expect(back.name).toBe('Renamed');
    expect(places(back)).toEqual(places(template(1)));
  });
});

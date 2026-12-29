import { describe, expect, it } from 'vitest';
import { InputSource, type Workflow } from '@backend/features/workflows';
import { withLink } from './workflow-edits';
import { withInput } from './workflow-input';
import { arranged, withPlacesOf } from './workflow-layout';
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

describe('arranged', () => {
  it('puts each stage under the one that leads to it, whatever goes back', () => {
    const scattered = {
      ...simple,
      stages: simple.stages!.map((stage, index) =>
        index === 0 ? stage : { ...stage, x: index * 77, y: -index * 50 },
      ),
    };
    expect(places(arranged(scattered, height))).toEqual(places(simple));
  });

  it('keeps the stage new tasks enter by in place, under those that come before', () => {
    expect(places(arranged(template(1), height))).toEqual({
      plan: [340, -140],
      approval: [340, 40],
      build: [340, 220],
      review: [340, 400],
      done: [340, 580],
    });
  });

  it('sets the stages of a row side by side, and leaves room to a link that skips one', () => {
    const skipping = arranged(withLink(simple, link('build', 'done')), height);
    const { build, review, done } = places(skipping);
    expect([build[0], done[0]]).toEqual([30, 30]);
    expect(Math.abs(review[0] - 30)).toBe(155);

    const forked = {
      ...simple,
      links: [link('build', 'review'), link('build', 'done')],
    };
    const side = places(arranged(forked, height));
    expect(side['review'][1]).toBe(side['done'][1]);
    expect(Math.abs(side['review'][0] - side['done'][0])).toBe(310);
  });

  it('gives a tall stage its room', () => {
    const tall = arranged(simple, (stage) => (stage.id === 'build' ? 200 : 98));
    expect(places(tall)['review']).toEqual([30, 322]);
  });

  it('puts the input back over the first stage, with its source', () => {
    const moved = withInput(simple, { source: InputSource.InputJira, x: 900, y: 900 });
    expect(arranged(moved, height).input).toEqual({
      source: InputSource.InputJira,
      x: 30,
      y: -140,
    });
  });

  it('never puts two stages at the same place, linked or not', () => {
    const stages = Array.from({ length: 7 }, (_, index) => ({
      ...simple.stages![1],
      id: `${index}`,
    }));
    const links = [link('0', '1'), link('1', '2'), link('2', '0'), link('3', '3'), link('0', '4')];
    const all = Object.values(places(arranged({ ...simple, stages, links }, height)));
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

import { describe, expect, it } from 'vitest';
import { Entry, Owner } from '@backend/features/workflows';
import {
  withEntryStage,
  withLink,
  withoutLink,
  withoutStage,
  withStage,
  withStageChanges,
  withStageOnLink,
} from './workflow-edits';
import { inputOf, withInput } from './workflow-input';
import { workflowFrom, WORKFLOW_TEMPLATES } from './workflow-templates';

const simple = workflowFrom(WORKFLOW_TEMPLATES[0], (text) => text);
const [build, review, done] = simple.stages!;

describe('the edits of a workflow', () => {
  it('adds a stage in a free place after another, linked from it', () => {
    const edited = withStage(simple, { id: 'new', name: 'New stage' }, build);
    expect(edited.stages!.at(-1)).toMatchObject({ x: review.x + 310, y: review.y });
    expect(edited.links!.at(-1)).toEqual({ fromStageId: 'build', toStageId: 'new', condition: '' });
    const last = withStage(simple, { id: 'new', name: 'New stage' }, done);
    expect(last.stages!.at(-1)).toMatchObject({ x: done.x, y: done.y + 180 });
    expect(last.links).toEqual(simple.links);
  });

  const added = { id: 'new', name: 'New stage' };
  const places = (workflow: typeof simple) =>
    Object.fromEntries(workflow.stages!.map(({ id, x, y }) => [id, [x, y]]));

  it('adds a stage on a link, and makes room for it', () => {
    const linked = withLink(simple, {
      fromStageId: 'build',
      toStageId: 'review',
      condition: 'ready',
    });
    const edited = withStageOnLink(linked, added, { fromStageId: 'build', toStageId: 'review' });
    expect(places(edited)).toEqual({
      build: [30, 40],
      new: [30, 220],
      review: [30, 400],
      done: [30, 580],
    });
    expect(edited.links!.slice(0, 2)).toEqual([
      { fromStageId: 'build', toStageId: 'new', condition: 'ready' },
      { fromStageId: 'new', toStageId: 'review', condition: '' },
    ]);
    expect(edited.links).toHaveLength(4);
  });

  it('moves nothing when a link has the room, and goes beside a stage in its middle', () => {
    const link = { fromStageId: 'build', toStageId: 'done' };
    const edited = withStageOnLink(withLink(simple, { ...link, condition: '' }), added, link);
    expect(places(edited)).toEqual({ ...places(simple), new: [340, 220] });
  });

  it('adds a stage on a link from side to side', () => {
    const plan = workflowFrom(WORKFLOW_TEMPLATES[1], (text) => text);
    const link = { fromStageId: 'plan', toStageId: 'approval' };
    const edited = places(withStageOnLink(plan, added, link));
    expect([edited['plan'], edited['new'], edited['approval']]).toEqual([
      [30, 40],
      [340, 40],
      [650, 40],
    ]);
  });

  it('adds the stage new tasks enter by, between the input and the one they did', () => {
    const edited = withEntryStage(simple, added);
    expect(places(edited)).toEqual({
      new: [30, 40],
      build: [30, 220],
      review: [30, 400],
      done: [30, 580],
    });
    expect(inputOf(edited)).toMatchObject({ x: 30, y: -140 });
    expect(edited.links!.at(-1)).toEqual({ fromStageId: 'new', toStageId: 'build', condition: '' });
    expect(edited.stages!.map(({ id, entry }) => [id, entry])).toEqual([
      ['build', 'manual'],
      ['review', 'pullRequestOpened'],
      ['done', 'pullRequestMerged'],
      ['new', 'created'],
    ]);
  });

  it('moves the input away when it is under the first stage', () => {
    const under = withInput(simple, { x: 30, y: 200 });
    expect(inputOf(withEntryStage(under, added))).toMatchObject({ x: 30, y: 400 });
  });

  it('gives each way to enter to one stage', () => {
    const entries = (entry: Entry) =>
      withStageChanges(simple, 'review', { entry }).stages!.map((stage) => stage.entry);
    expect(entries(Entry.EntryCreated)).toEqual(['manual', 'created', 'pullRequestMerged']);
    expect(entries(Entry.EntryManual)).toEqual(['created', 'manual', 'pullRequestMerged']);
  });

  it('removes a stage with its links, but never the last one', () => {
    const edited = withoutStage(simple, 'review');
    expect(edited.stages!.map((stage) => stage.id)).toEqual(['build', 'done']);
    expect(edited.links).toEqual([]);
    const alone = withoutStage(edited, 'done');
    expect(withoutStage(alone, 'build')).toBe(alone);
  });

  it('sets the condition of a link in place, and removes only that link', () => {
    const link = { fromStageId: 'build', toStageId: 'review', condition: 'ready' };
    const edited = withLink(simple, link);
    expect(edited.links![0]).toEqual(link);
    expect(edited.links).toHaveLength(3);
    expect(withoutLink(edited, link).links!.map((left) => left.fromStageId)).toEqual([
      'review',
      'review',
    ]);
  });
});

describe('the templates', () => {
  it('list the cases to test where the user looks at the work before the end', () => {
    for (const template of WORKFLOW_TEMPLATES) {
      const { stages, links, name } = workflowFrom(template, (text) => text);
      const end = stages!.find(({ final }) => final)?.id;
      const before = stages!.filter(({ id, owner }) => {
        const leads = links!.some((link) => link.fromStageId === id && link.toStageId === end);
        return leads && owner === Owner.OwnerHuman;
      });
      const listing = stages!.filter(({ testCases }) => testCases);
      expect(
        listing.map(({ id }) => id),
        name,
      ).toEqual(before.map(({ id }) => id));
    }
  });
});

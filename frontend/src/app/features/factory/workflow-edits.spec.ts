import { describe, expect, it } from 'vitest';
import { Entry } from '@backend/features/workflows';
import { withLink, withoutLink, withoutStage, withStage, withStageChanges } from './workflow-edits';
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

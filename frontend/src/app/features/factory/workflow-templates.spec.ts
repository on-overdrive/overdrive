import { describe, expect, it } from 'vitest';
import { Entry, Owner } from '@backend/features/workflows';
import { approvedStages, changesReturn, nextStages } from './stage-paths';
import { workflowFrom, WORKFLOW_TEMPLATES } from './workflow-templates';

const workflows = WORKFLOW_TEMPLATES.map((template) => workflowFrom(template, (text) => text));
const planFirst = workflows.find(({ name }) => name === 'Plan first')!;

describe('WORKFLOW_TEMPLATES', () => {
  it('has the user look at the work before the end', () => {
    for (const workflow of workflows) {
      const end = workflow.stages!.find(({ entry }) => entry === Entry.EntryPullRequestMerged);
      const before = workflow
        .links!.filter(({ toStageId }) => toStageId === end?.id)
        .map(({ fromStageId }) => workflow.stages!.find(({ id }) => id === fromStageId)!.owner);
      expect(before, workflow.name).toEqual(end ? [Owner.OwnerHuman] : []);
    }
  });

  it('goes from the review of the agent to that of the user, who can ask for changes', () => {
    const names = (stageId: string) =>
      nextStages(planFirst, stageId).map(({ stage }) => stage.name);
    expect(names('review')).toEqual(['Implementation', 'Your review']);
    expect(names('user-review')).toEqual(['Implementation', 'Done']);
    expect(approvedStages(planFirst, 'user-review').map(({ stage }) => stage.id)).toEqual(['done']);
    const back = changesReturn(planFirst, 'user-review')!;
    expect([back.stage.id, back.next.id]).toEqual(['build', 'review']);
  });

  it('keeps each stage in a place of its own', () => {
    for (const { name, stages } of workflows) {
      const places = stages!.map(({ x, y }) => `${x},${y}`);
      expect(new Set(places).size, name).toBe(places.length);
    }
  });
});

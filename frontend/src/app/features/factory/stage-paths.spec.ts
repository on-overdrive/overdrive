import { describe, expect, it } from 'vitest';
import { Entry, Owner, type Stage, type Workflow } from '@backend/features/workflows';
import { approvedStages, changesReturn } from './stage-paths';

const stage = (id: string, owner = Owner.OwnerAgent) =>
  ({ id, owner, entry: Entry.EntryManual, final: false }) as Stage;

describe('the ways out of a review', () => {
  /** The pull request follows the review, which it can send the task back to. */
  const workflow = {
    stages: [
      stage('build'),
      stage('discuss', Owner.OwnerHuman),
      stage('check'),
      stage('review', Owner.OwnerHuman),
      stage('publish'),
      stage('run'),
    ],
    links: [
      ['build', 'discuss'],
      ['discuss', 'build'],
      ['build', 'check'],
      ['check', 'build'],
      ['check', 'review'],
      ['review', 'publish'],
      ['publish', 'review'],
      ['review', 'run'],
    ].map(([fromStageId, toStageId]) => ({ fromStageId, toStageId, condition: '' })),
  } as Workflow;

  it('sends changes to an earlier stage, never to one that follows', () => {
    const back = changesReturn(workflow, 'review');
    expect([back?.stage.id, back?.next.id]).toEqual(['build', 'check']);
  });

  it('offers every stage that follows once approved', () => {
    const ids = approvedStages(workflow, 'review').map((next) => next.stage.id);
    expect(ids).toEqual(['publish', 'run']);
  });
});

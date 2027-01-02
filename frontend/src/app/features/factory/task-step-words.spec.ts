import { describe, expect, it } from 'vitest';
import type { Task } from '@backend/domain';
import { Owner, type Stage } from '@backend/features/workflows';
import type { PullRequest } from '@backend/features/reviews';
import { factoryTask, withTests } from './factory-task';
import { stepWords } from './task-step-words';
import { workflowFrom, WORKFLOW_TEMPLATES } from './workflow-templates';

const simple = { ...workflowFrom(WORKFLOW_TEMPLATES[0], (text) => text), id: 'simple' };
const pullRequest = { number: 128, state: 'open' } as PullRequest;
const stage = { name: 'Done' } as Stage;

function entryIn(stageId: string, owner: Owner = Owner.$zero) {
  const placement = { taskId: 'task', workflowId: 'simple', stageId, owner };
  return factoryTask({ id: 'task' } as Task, [simple], placement)!;
}

describe('the words of a step', () => {
  const context = { stage, pullRequest, forge: 'GitLab' };
  const cases = (checked: number) =>
    withTests(entryIn('review'), { text: '', total: 3, checked, failed: 0 });

  it('tell what merging and moving do while cases are left', () => {
    const quiet = true;
    expect(stepWords({ action: 'merge', quiet }, cases(1), context).why.text).toContain(
      'do not pass yet: merging',
    );
    expect(stepWords({ action: 'move', quiet }, cases(1), context).why.text).toContain(
      'can move on all the same',
    );
    expect(stepWords({ action: 'move' }, cases(3), context).why.text).toContain('Every case');
    expect(stepWords({ action: 'move' }, entryIn('review'), context).why.text).toContain(
      'This stage is yours',
    );
  });

  it('name the pull request and its forge', () => {
    const { label } = stepWords({ action: 'merge' }, cases(3), context);
    expect(label.values).toEqual({ number: 128, forge: 'GitLab' });
  });

  it('tell a review of the user from a merge without a pull request', () => {
    const why = (entry: ReturnType<typeof entryIn>) =>
      stepWords({ action: 'review' }, entry, context).why.text;
    expect(why(entryIn('review'))).toContain('This stage is yours');
    expect(why(entryIn('build', Owner.OwnerHuman))).toContain('then merge it');
  });
});

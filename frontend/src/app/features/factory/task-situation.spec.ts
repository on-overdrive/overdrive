import { describe, expect, it } from 'vitest';
import { TaskStatus, type Task } from '@backend/domain';
import { HoldReason, Mover, Owner, type Hold, type TaskMove } from '@backend/features/workflows';
import { factoryTask, withTests } from './factory-task';
import { approvedStages } from './stage-paths';
import { mainActionOf, reportFor, situationOf } from './task-situation';
import { workflowFrom, WORKFLOW_TEMPLATES } from './workflow-templates';

const simple = { ...workflowFrom(WORKFLOW_TEMPLATES[0], (text) => text), id: 'simple' };

interface Case {
  stage?: string;
  owner?: Owner;
  status?: TaskStatus;
  checking?: boolean;
  hold?: HoldReason;
  /** The cases, those checked and those that fail. */
  tests?: [total: number, checked: number, failed: number];
  last?: Partial<TaskMove>;
  mergeable?: boolean;
}

function judge(given: Case) {
  const { stage = 'build', owner = Owner.$zero, tests, last, mergeable = false } = given;
  const task = { id: 'task', status: given.status ?? TaskStatus.TaskStatusIdle } as Task;
  const placement = { taskId: 'task', workflowId: 'simple', stageId: stage, owner };
  const hold = given.hold ? ({ reason: given.hold } as Hold) : undefined;
  let entry = factoryTask(
    { ...task, worktreePath: '/work' },
    [simple],
    placement,
    '',
    false,
    given.checking,
    hold,
  )!;
  if (tests) {
    const [total, checked, failed] = tests;
    entry = withTests(entry, { text: '', total, checked, failed });
  }
  const situation = situationOf(entry, last ? [last as TaskMove] : []);
  const main = mainActionOf(entry, {
    situation,
    mergeable,
    returnsTo: simple.stages![0],
    onward: approvedStages(simple, stage),
  });
  return [situation, main];
}

const inBuild = { fromStageId: 'build', toStageId: 'build' };
const merges = { ...inBuild, movedBy: Mover.MoverAgent };
const human = Owner.OwnerHuman;

describe('the state of a task and its main action', () => {
  it.each<[string, Case, ReturnType<typeof judge>]>([
    ['an agent at work', { status: TaskStatus.TaskStatusRunning }, [undefined, undefined]],
    ['a question', { status: TaskStatus.TaskStatusWaitingForInput }, [undefined, undefined]],
    ['checks that run', { checking: true }, ['checking', undefined]],
    ['a stall', { hold: HoldReason.HoldTurnEnded }, ['stalled', 'resume']],
    ['a pause, which ends by itself', { hold: HoldReason.HoldPaused }, ['paused', undefined]],
    ['a failed agent', { status: TaskStatus.TaskStatusFailed }, [undefined, 'open']],
    ['too many rounds', { owner: human, last: { stopped: true } }, ['stopped', 'review']],
    ['a task to merge', { owner: human, last: merges, mergeable: true }, ['toMerge', 'merge']],
    ['a merge without pull request', { owner: human, last: merges }, ['toMerge', 'review']],
    ['a task the user took', { owner: human }, ['taken', 'review']],
    ['a review', { stage: 'review' }, [undefined, 'review']],
    ['cases to check', { stage: 'review', tests: [3, 1, 0] }, [undefined, 'review']],
    ['cases that fail', { stage: 'review', tests: [3, 2, 1] }, [undefined, 'sendBack']],
    ['cases that pass', { stage: 'review', tests: [3, 3, 0] }, [undefined, 'move']],
    [
      'cases that pass, whose merge ends the task',
      { stage: 'review', tests: [3, 3, 0], mergeable: true },
      [undefined, 'merge'],
    ],
    ['the end', { stage: 'done' }, [undefined, undefined]],
    ['a failure found after the end', { stage: 'done', tests: [3, 3, 1] }, [undefined, 'sendBack']],
  ])('of %s', (_, given, expected) => {
    expect(judge(given)).toEqual(expected);
  });

  it('shows the report of the last arrival to the user alone', () => {
    const arrival = { fromStageId: 'build', toStageId: 'review', report: 'Added a cart' };
    const moves = [arrival, { ...inBuild, movedBy: Mover.MoverUser }] as TaskMove[];
    const at = (stageId: string, owner: Owner) =>
      factoryTask({ id: 'task' } as Task, [simple], {
        taskId: 'task',
        workflowId: 'simple',
        stageId,
        owner,
      })!;
    expect(reportFor(at('review', Owner.$zero), moves)?.report).toBe('Added a cart');
    expect(reportFor(at('review', Owner.OwnerAgent), moves)).toBeUndefined();
    expect(reportFor(at('build', human), moves)).toBeUndefined();
  });
});

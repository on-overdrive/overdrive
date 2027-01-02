import { describe, expect, it } from 'vitest';
import {
  Act,
  BaseResult,
  CheckResult,
  Mover,
  type PastMove,
  type TaskMove,
} from '@backend/features/workflows';
import { factoryHistoryLines } from './factory-history-lines';
import { workflowFrom, WORKFLOW_TEMPLATES } from './workflow-templates';

const workflow = (id: string) => ({
  ...workflowFrom(WORKFLOW_TEMPLATES[0], (text) => text),
  id,
});

/** Something that happened to a task, at a minute. */
const past = (taskId: string, minute: number, fields: Partial<TaskMove> = {}): PastMove => ({
  taskId,
  detailed: false,
  move: {
    id: minute,
    workflowId: 'simple',
    fromStageId: 'build',
    fromStage: 'Build',
    toStageId: 'build',
    toStage: 'Build',
    movedAt: new Date(Date.UTC(2026, 11, 1, 9, minute)).toISOString(),
    movedBy: Mover.MoverChecks,
    report: '',
    checks: CheckResult.$zero,
    base: null,
    output: '',
    stopped: false,
    unconfined: false,
    act: Act.$zero,
    agent: 'claude-code',
    ...fields,
  },
});
const failed = { checks: CheckResult.CheckFailed };
const byUser = (act: Act, agent = 'claude-code') => ({ movedBy: Mover.MoverUser, act, agent });
/** The lines as read from the newest, given from the oldest. */
const read = (...moves: PastMove[]) =>
  factoryHistoryLines(moves.reverse(), [workflow('simple')]).map(
    ({ taskId, what, moves: told }) => `${taskId} ${what.text} ${told.length}`,
  );

describe('the history of the factory', () => {
  it('makes one line of what repeats in a task, whatever the others do meanwhile', () => {
    expect(
      read(
        past('one', 1, failed),
        past('two', 2, { checks: CheckResult.CheckCancelled }),
        past('one', 3, failed),
        past('two', 4, failed),
      ),
    ).toEqual(['two Checks failed 1', 'one Checks failed 2', 'two Checks cancelled 1']);
  });

  it('keeps apart what two agents did', () => {
    const lines = read(past('one', 1, failed), past('one', 2, { ...failed, agent: 'codex' }));
    expect(lines).toHaveLength(2);
  });

  it('leaves out only the changes of hands that undo each other', () => {
    const { ActTaken, ActGivenBack } = Act;
    expect(read(past('one', 1, byUser(ActTaken)), past('one', 2, byUser(ActGivenBack)))).toEqual(
      [],
    );
    // A filter may hide the one between them.
    expect(read(past('one', 1, byUser(ActTaken)), past('one', 3, byUser(ActTaken)))).toEqual([
      'one Taken over 2',
    ]);
  });

  it('tells a way back by the workflow of each move, and none it does not know', () => {
    const back = { fromStageId: 'review', toStageId: 'build' };
    const lines = factoryHistoryLines(
      [past('one', 2, back), past('two', 1, { ...back, workflowId: 'gone' })],
      [workflow('simple')],
    );
    expect(lines.map(({ what }) => what.text)).toEqual([
      'Sent back to {stage}',
      'Moved to {stage}',
    ]);
  });

  it('unfolds what has more to tell, and shows what stopped a task as a failure', () => {
    const base = { branch: 'main', stale: false, unpushed: false, unconfirmed: false };
    const conflicts = { ...base, result: BaseResult.BaseConflicts, files: ['a.ts'] };
    const lines = factoryHistoryLines(
      [
        past('one', 4, { base: conflicts }),
        { ...past('two', 3, failed), detailed: true },
        past('three', 2, { ...failed, stopped: true }),
      ],
      [],
    );
    expect(lines.map(({ detailed }) => detailed)).toEqual([true, true, false]);
    expect(lines[0].what.failed).toBe(true);
    expect(lines[2].facts).toEqual([{ text: 'Came back too often', values: {}, failed: true }]);
  });
});

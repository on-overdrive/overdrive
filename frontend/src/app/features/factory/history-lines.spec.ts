import { describe, expect, it } from 'vitest';
import { Act, BaseResult, CheckResult, Mover, type TaskMove } from '@backend/features/workflows';
import { historyLines } from './history-lines';
import { workflowFrom, WORKFLOW_TEMPLATES } from './workflow-templates';

const simple = { ...workflowFrom(WORKFLOW_TEMPLATES[0], (text) => text), id: 'simple' };

let identifier = 0;
const move = (from: string, to: string, fields: Partial<TaskMove> = {}): TaskMove => ({
  id: ++identifier,
  workflowId: 'simple',
  fromStageId: from,
  fromStage: from,
  toStageId: to,
  toStage: to,
  movedAt: '',
  movedBy: Mover.MoverAgent,
  report: '',
  checks: CheckResult.$zero,
  base: null,
  output: '',
  stopped: false,
  unconfined: false,
  act: Act.$zero,
  agent: '',
  ...fields,
});
const byUser = (act = Act.$zero) => move('build', 'build', { movedBy: Mover.MoverUser, act });
const byChecks = (checks: CheckResult, fields: Partial<TaskMove> = {}) =>
  move('build', 'build', { movedBy: Mover.MoverChecks, checks, ...fields });
const started = () => move('', 'build', { movedBy: Mover.MoverUser });

/** The lines as read, the first thing that happened first. */
const read = (...moves: TaskMove[]) =>
  historyLines(moves, [simple])
    .reverse()
    .map(({ what, by, facts, moves: told }) =>
      [
        what.text.replace(/\{(\w+)\}/g, (_, name: string) => String(what.values[name])),
        by,
        ...(told.length > 1 ? [told.length] : []),
        ...facts.map(({ text }) => text),
      ].join(' · '),
    );

describe('the history of a task', () => {
  it('tells a start, a move on and a return apart', () => {
    expect(
      read(
        started(),
        move('build', 'review', { movedBy: Mover.MoverPullRequest }),
        move('review', 'build', { movedBy: Mover.MoverUser }),
        move('build', 'review', { checks: CheckResult.CheckPassed }),
        move('review', 'done', { movedBy: Mover.MoverPullRequest }),
      ),
    ).toEqual([
      'Started in build · You',
      'Moved to review · Pull request',
      'Sent back to build · You',
      'Moved to review · Agent · Checks passed',
      'Moved to done · Pull request',
    ]);
  });

  it('tells what the user did in a stage', () => {
    expect(read(started(), byUser(Act.ActTaken))).toContain('Taken over · You');
    expect(read(started(), byUser(Act.ActGivenBack))).toContain('Given back to the agent · You');
    expect(read(started(), byUser(Act.ActResumed))).toContain('Resumed · You');
  });

  it('leaves out the changes of hands that undo each other, in old lines too', () => {
    const start = 'Started in build · You';
    expect(read(started(), byUser(), byUser(), byUser(), byUser())).toEqual([start]);
    expect(read(started(), byUser(), byUser(), byUser())).toEqual([start, 'Changed hands · You']);
    expect(read(started(), byUser(Act.ActTaken), byUser(Act.ActGivenBack))).toEqual([start]);
    const resumed = byUser(Act.ActResumed);
    expect(read(started(), byUser(Act.ActTaken), resumed, byUser(Act.ActTaken))).toHaveLength(4);
  });

  it('makes one line of what repeats, and keeps each of its moves', () => {
    const failed = () => byChecks(CheckResult.CheckFailed, { output: 'red' });
    const resumed = () => byUser(Act.ActResumed);
    const moves = [started(), failed(), failed(), resumed(), resumed(), resumed(), failed()];
    expect(read(...moves)).toEqual([
      'Started in build · You',
      'Checks failed · Checks · 2',
      'Resumed · You · 3',
      'Checks failed · Checks',
    ]);
    const [, , checks] = historyLines(moves, [simple]);
    expect(checks.moves).toEqual([moves[2], moves[1]]);
    expect(checks.what.failed).toBe(true);
  });

  it('tells what bringing in the base gave, and what the checks ran on', () => {
    const base = { branch: 'main', files: [], unpushed: false, unconfirmed: false, stale: false };
    expect(
      read(
        byChecks(CheckResult.$zero, { base: { ...base, result: BaseResult.BaseConflicts } }),
        move('build', 'review', {
          checks: CheckResult.CheckPassed,
          unconfined: true,
          base: { ...base, result: BaseResult.BaseMerged, stale: true },
        }),
      ),
    ).toEqual([
      'Conflicts with main · Checks',
      'Moved to review · Agent · Merged the latest {branch} · Its remote could not be reached' +
        ' · Checks passed · Outside the sandbox, as you allowed',
    ]);
  });

  it('tells a task left to merge, and one that came back too often', () => {
    expect(
      read(
        move('build', 'build', { checks: CheckResult.CheckPassed }),
        byChecks(CheckResult.CheckFailed, { stopped: true }),
      ),
    ).toEqual([
      'Left for you to merge · Agent · Checks passed',
      'Checks failed · Checks · Came back too often',
    ]);
  });
});

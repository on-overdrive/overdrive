import { describe, expect, it } from 'vitest';
import { Act, BaseResult, CheckResult, Mover, type MoveKind } from '@backend/features/workflows';
import { wordsOf } from './history-lines';
import { workflowFrom, WORKFLOW_TEMPLATES } from './workflow-templates';

const simple = { ...workflowFrom(WORKFLOW_TEMPLATES[0], (text) => text), id: 'simple' };

const kind = (from: string, to: string, fields: Partial<MoveKind> = {}): MoveKind => ({
  workflowId: 'simple',
  fromStageId: from,
  fromStage: from,
  toStageId: to,
  toStage: to,
  movedBy: Mover.MoverAgent,
  checks: CheckResult.$zero,
  baseResult: BaseResult.$zero,
  baseBranch: '',
  baseStale: false,
  stopped: false,
  unconfined: false,
  act: Act.$zero,
  agent: '',
  ...fields,
});
const inBuild = (movedBy: Mover, fields: Partial<MoveKind> = {}) =>
  kind('build', 'build', { movedBy, ...fields });

const read = (event: MoveKind) => {
  const { what, by, facts } = wordsOf(event, [simple]);
  return [
    what.text.replace(/\{(\w+)\}/g, (_, name: string) => String(what.values[name])),
    by,
    ...facts.map(({ text }) => text),
  ].join(' · ');
};

describe('the words of the history', () => {
  it.each([
    [kind('', 'build', { movedBy: Mover.MoverUser }), 'Started in build · You'],
    [
      kind('build', 'review', { movedBy: Mover.MoverPullRequest }),
      'Moved to review · Pull request',
    ],
    [kind('review', 'build', { movedBy: Mover.MoverUser }), 'Sent back to build · You'],
    // Nothing tells a way back in a workflow that is gone.
    [kind('review', 'build', { workflowId: 'gone' }), 'Moved to build · Agent'],
    [
      kind('build', 'review', { checks: CheckResult.CheckPassed }),
      'Moved to review · Agent · Checks passed',
    ],
  ])('tell a start, a move on and a return apart: %#', (event, words) => {
    expect(read(event)).toBe(words);
  });

  it.each([
    [Act.ActTaken, 'Taken over · You'],
    [Act.ActGivenBack, 'Given back to the agent · You'],
    [Act.ActResumed, 'Resumed · You'],
    [Act.$zero, 'Changed hands · You'],
  ])('tell what the user did in a stage: %s', (act, words) => {
    expect(read(inBuild(Mover.MoverUser, { act }))).toBe(words);
  });

  it('tell what bringing in the base gave, and what the checks ran on', () => {
    const conflicts = { baseResult: BaseResult.BaseConflicts, baseBranch: 'main' };
    expect(read(inBuild(Mover.MoverChecks, conflicts))).toBe('Conflicts with main · Checks');
    expect(wordsOf(inBuild(Mover.MoverChecks, conflicts), []).what.failed).toBe(true);
    const merged = {
      checks: CheckResult.CheckPassed,
      unconfined: true,
      baseResult: BaseResult.BaseMerged,
      baseStale: true,
    };
    expect(read(kind('build', 'review', merged))).toBe(
      'Moved to review · Agent · Merged the latest {branch} · Its remote could not be reached' +
        ' · Checks passed · Outside the sandbox, as you allowed',
    );
  });

  it('tell a task left to merge, and one that came back too often', () => {
    expect(read(inBuild(Mover.MoverAgent, { checks: CheckResult.CheckPassed }))).toBe(
      'Left for you to merge · Agent · Checks passed',
    );
    const stopped = inBuild(Mover.MoverChecks, { checks: CheckResult.CheckFailed, stopped: true });
    expect(read(stopped)).toBe('Checks failed · Checks · Came back too often');
    expect(wordsOf(stopped, []).facts[0].failed).toBe(true);
  });
});

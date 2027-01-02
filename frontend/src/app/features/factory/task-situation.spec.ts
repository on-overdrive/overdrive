import { describe, expect, it } from 'vitest';
import { TaskStatus, type Task } from '@backend/domain';
import {
  CheckResult,
  HoldReason,
  Mover,
  Owner,
  TestListState,
  type Hold,
  type TaskMove,
  type TestList,
} from '@backend/features/workflows';
import { factoryTask, withTests } from './factory-task';
import { approvedStages } from './stage-paths';
import {
  asksSomething,
  failedChecksOf,
  isTested,
  nextStepOf,
  reportFor,
  sinceWhen,
  situationOf,
} from './task-situation';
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
  words?: string;
  inTerminal?: boolean;
  /** Whether the branch has changes: it has, unless told; null while it is not known. */
  changed?: boolean | null;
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
  const changed = given.changed === null ? undefined : (given.changed ?? true);
  const branch = { changed, mergeable };
  const situation = situationOf(entry, last ? [last as TaskMove] : [], branch);
  const step = nextStepOf(entry, {
    situation,
    inTerminal: !!given.inTerminal,
    words: given.words ?? '',
    ...branch,
    returnsTo: simple.stages![0],
    onward: approvedStages(simple, stage),
  });
  return [situation, step && `${step.quiet ? 'quiet ' : ''}${step.action}`];
}

const inBuild = { fromStageId: 'build', toStageId: 'build' };
const merges = { ...inBuild, movedBy: Mover.MoverAgent };
const human = Owner.OwnerHuman;

describe('the state of a task and its next step', () => {
  it.each<[string, Case, ReturnType<typeof judge>]>([
    ['an agent at work', { status: TaskStatus.TaskStatusRunning }, [undefined, undefined]],
    ['a question', { status: TaskStatus.TaskStatusWaitingForInput }, [undefined, undefined]],
    [
      'a question only the terminal shows',
      { status: TaskStatus.TaskStatusWaitingForInput, inTerminal: true },
      [undefined, 'terminal'],
    ],
    ['checks that run', { checking: true }, ['checking', 'quiet cancel']],
    ['a stall', { hold: HoldReason.HoldTurnEnded, words: 'Done.' }, ['stalled', 'continue']],
    [
      'a stall on a question, which is answered rather',
      { hold: HoldReason.HoldTurnEnded, words: 'Should I round down?' },
      ['stalled', undefined],
    ],
    [
      'a question from before the agent stopped',
      { hold: HoldReason.HoldStopped, words: 'Should I round down?' },
      ['stalled', 'continue'],
    ],
    ['interrupted checks', { hold: HoldReason.HoldInterrupted }, ['stalled', 'continue']],
    [
      'a pause, which ends by itself',
      { hold: HoldReason.HoldPaused },
      ['paused', 'quiet continue'],
    ],
    ['a failed agent', { status: TaskStatus.TaskStatusFailed }, [undefined, undefined]],
    ['too many rounds', { owner: human, last: { stopped: true } }, ['stopped', undefined]],
    ['a task to merge', { owner: human, last: merges, mergeable: true }, ['toMerge', 'merge']],
    ['a merge without pull request', { owner: human, last: merges }, ['toMerge', 'review']],
    [
      'a review not known to have a change',
      { stage: 'review', changed: null },
      [undefined, undefined],
    ],
    ['a review of no change', { stage: 'review', changed: false }, ['empty', 'quiet move']],
    [
      'a merge of no change',
      { owner: human, last: merges, changed: false },
      ['empty', 'quiet move'],
    ],
    [
      'a pull request that merges into another branch',
      { owner: human, last: merges, mergeable: true, changed: false },
      ['toMerge', 'merge'],
    ],
    [
      'cases of the user without a change',
      { stage: 'review', tests: [1, 1, 0], changed: false },
      [undefined, 'move'],
    ],
    [
      'a stall without a change',
      { hold: HoldReason.HoldTurnEnded, changed: false },
      ['stalled', 'continue'],
    ],
    ['a task the user took, unchanged', { owner: human, changed: false }, [undefined, undefined]],
    [
      'too many rounds without a change',
      { owner: human, last: { stopped: true }, changed: false },
      ['stopped', undefined],
    ],
    ['the end without a change', { stage: 'done', changed: false }, [undefined, undefined]],
    ['a task the user took', { owner: human }, [undefined, undefined]],
    ['a review', { stage: 'review' }, [undefined, 'review']],
    ['cases to check', { stage: 'review', tests: [3, 1, 0] }, [undefined, 'quiet move']],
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
    // Once merged, the last report sums up the task.
    const merged = { fromStageId: 'review', toStageId: 'done', report: '' } as TaskMove;
    expect(reportFor(at('done', Owner.$zero), [...moves, merged])?.report).toBe('Added a cart');
  });

  it.each([
    ['I added it. Should I round down?', true],
    ['Should I round down?\n\nI did it: `a ? b : c` is gone.', true],
    ['Why it failed? A typo.\n\nIt is fixed.', false],
    ['需要四舍五入吗？', true],
    ['هل أقرّب إلى الأسفل؟', true],
    ['', false],
  ])('reads whether “%s” asks something', (message, asks) => {
    expect(asksSomething(message)).toBe(asks);
  });

  it('shows what failed checks printed only to a user who has to decide', () => {
    const failed = { checks: CheckResult.CheckFailed, output: '1 test failed' } as TaskMove;
    const passed = { checks: CheckResult.CheckPassed, output: '' } as TaskMove;
    expect(failedChecksOf('stopped', [failed])).toBe('1 test failed');
    expect(failedChecksOf('stalled', [failed, {} as TaskMove])).toBe('1 test failed');
    expect(failedChecksOf('stopped', [failed, passed])).toBe('');
    expect(failedChecksOf(undefined, [failed])).toBe('');
  });

  it('tells since when a task waits: its stall, its arrival to the user, or its last status', () => {
    const task = { id: 'task', status: TaskStatus.TaskStatusIdle, updatedAt: 'status' } as Task;
    const moves = [{ movedAt: 'arrival' }] as TaskMove[];
    const at = (stageId: string, hold?: Hold) =>
      factoryTask(
        task,
        [simple],
        { taskId: 'task', workflowId: 'simple', stageId, owner: Owner.$zero },
        '',
        false,
        false,
        hold,
      )!;
    const hold = { reason: HoldReason.HoldTurnEnded, since: 'stall' } as Hold;
    expect(sinceWhen(at('build', hold), moves)).toBe('stall');
    expect(sinceWhen(at('review'), moves)).toBe('arrival');
    expect(sinceWhen(at('build'), moves)).toBe('status');
  });

  it('leaves the place to the report while a branch has nothing to test', () => {
    const entry = factoryTask({ id: 'task' } as Task, [simple], {
      taskId: 'task',
      workflowId: 'simple',
      stageId: 'review',
      owner: Owner.$zero,
    })!;
    const list = (state: TestListState, count = 0) =>
      ({ state, nothingToTest: '', cases: Array(count).fill({}) }) as unknown as TestList;
    expect(isTested(entry, list(TestListState.TestsWriting))).toBe(true);
    expect(isTested(entry, list(TestListState.TestsUnchanged))).toBe(false);
    expect(isTested(entry, list(TestListState.TestsUnchanged, 1))).toBe(true);
  });
});

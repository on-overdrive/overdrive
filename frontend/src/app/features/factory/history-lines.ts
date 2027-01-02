import {
  Act,
  BaseResult,
  CheckResult,
  Mover,
  type TaskMove,
  type Workflow,
} from '@backend/features/workflows';
import type { Phrase } from './phrase';
import { goesBack } from './stage-paths';

/** What is told of an event, which may be a failure. */
export interface HistoryPhrase extends Phrase {
  failed?: boolean;
}

/** What happened to a task, once or several times in a row. */
export interface HistoryLine {
  what: HistoryPhrase;
  /** Who did it, for the interface to translate. */
  by: string;
  facts: HistoryPhrase[];
  /** The moves it tells, the last one first. */
  moves: TaskMove[];
}

const MOVERS: Record<string, string> = {
  [Mover.MoverAgent]: 'Agent',
  [Mover.MoverUser]: 'You',
  [Mover.MoverPullRequest]: 'Pull request',
  [Mover.MoverChecks]: 'Checks',
};

const CHECKS: Record<string, string> = {
  [CheckResult.CheckRunning]: 'Checks running',
  [CheckResult.CheckPassed]: 'Checks passed',
  [CheckResult.CheckFailed]: 'Checks failed',
  [CheckResult.CheckChanged]: 'Files changed during the checks',
  [CheckResult.CheckMissing]: 'Not checked',
  [CheckResult.CheckCancelled]: 'Checks cancelled',
  [CheckResult.CheckInterrupted]: 'Checks interrupted',
};
const FAILURES: readonly CheckResult[] = [CheckResult.CheckFailed, CheckResult.CheckChanged];
/** The results that let a task move on. */
const CLEARED: readonly CheckResult[] = [CheckResult.CheckPassed, CheckResult.CheckMissing];

/** What bringing in the base gave; one already up to date goes without saying. */
const BASES: Record<string, string> = {
  [BaseResult.BaseMerged]: 'Merged the latest {branch}',
  [BaseResult.BaseConflicts]: 'Conflicts with {branch}',
  [BaseResult.BaseBlocked]: 'Uncommitted work kept the latest base out',
  [BaseResult.BaseUnknown]: 'The target of the pull request could not be read',
};

const ACTS: Record<string, string> = {
  [Act.ActTaken]: 'Taken over',
  [Act.ActGivenBack]: 'Given back to the agent',
  [Act.ActResumed]: 'Resumed',
};

/** Whether the task stayed in its stage. */
function stays(move: TaskMove): boolean {
  return move.fromStageId !== '' && move.fromStageId === move.toStageId;
}

/** Whether an agent was done in its stage, and left the user its pull request to merge. */
export function waitsForMerge(move: TaskMove | undefined): boolean {
  return !!move && stays(move) && move.movedBy === Mover.MoverAgent;
}

/**
 * Whether the task went from the agent to the user or the other way, where it
 * was. Lines written before acts were kept do not tell which.
 */
function changesHands(move: TaskMove): boolean {
  return stays(move) && move.movedBy === Mover.MoverUser && move.act !== Act.ActResumed;
}

function phrase(text: string, values: Record<string, string> = {}, failed = false): HistoryPhrase {
  return { text, values, failed };
}

function checksOf(move: TaskMove): HistoryPhrase {
  return phrase(CHECKS[move.checks] ?? '', {}, FAILURES.includes(move.checks));
}

function baseOf(move: TaskMove): HistoryPhrase {
  return phrase(BASES[move.base?.result ?? ''] ?? '', { branch: move.base?.branch ?? '' });
}

/** What happened in a move. */
function whatHappened(move: TaskMove, workflow: Workflow | undefined): HistoryPhrase {
  const stage = { stage: move.toStage };
  if (move.fromStage === '') {
    return phrase('Started in {stage}', stage);
  }
  if (!stays(move)) {
    const back = goesBack(workflow, move.fromStageId, move.toStageId);
    return phrase(back ? 'Sent back to {stage}' : 'Moved to {stage}', stage);
  }
  if (changesHands(move)) {
    return phrase(ACTS[move.act] ?? 'Changed hands');
  }
  if (move.act) {
    return phrase(ACTS[move.act] ?? '');
  }
  if (move.checks && !CLEARED.includes(move.checks)) {
    return checksOf(move);
  }
  return waitsForMerge(move) ? phrase('Left for you to merge') : baseOf(move);
}

function factsOf(move: TaskMove, what: HistoryPhrase): HistoryPhrase[] {
  return [
    baseOf(move),
    phrase(move.base?.stale ? 'Its remote could not be reached' : ''),
    checksOf(move),
    phrase(move.unconfined ? 'Outside the sandbox, as you allowed' : ''),
    phrase(move.stopped ? 'Came back too often' : ''),
  ].filter(({ text }) => text && text !== what.text);
}

/**
 * Leaves out the changes of hands that undo each other: two in a row leave the
 * task with whoever had it.
 */
function withoutDetours(moves: readonly TaskMove[]): TaskMove[] {
  const kept: TaskMove[] = [];
  for (const move of moves) {
    const last = kept.at(-1);
    if (last && changesHands(last) && changesHands(move)) {
      kept.pop();
    } else {
      kept.push(move);
    }
  }
  return kept;
}

/** Tells the history of a task, the last things first; what repeats is one line. */
export function historyLines(
  moves: readonly TaskMove[],
  workflow: Workflow | undefined,
): HistoryLine[] {
  const lines: HistoryLine[] = [];
  for (const move of withoutDetours(moves)) {
    const what = whatHappened(move, workflow);
    const line = { what, by: MOVERS[move.movedBy] ?? '', facts: factsOf(move, what) };
    const last = lines[0];
    if (last && isSame(last, line)) {
      last.moves.unshift(move);
    } else {
      lines.unshift({ ...line, moves: [move] });
    }
  }
  return lines;
}

function isSame(line: HistoryLine, other: Omit<HistoryLine, 'moves'>): boolean {
  const { what, by, facts } = line;
  return JSON.stringify({ what, by, facts }) === JSON.stringify(other);
}

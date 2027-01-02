import {
  Act,
  BaseResult,
  CheckResult,
  Mover,
  type MoveKind,
  type Workflow,
} from '@backend/features/workflows';
import type { Phrase } from './phrase';
import { goesBack } from './stage-paths';

/** What is told of an event, which may be a failure. */
export interface HistoryPhrase extends Phrase {
  failed?: boolean;
}

/** What is told of a kind of event. */
export interface EventWords {
  what: HistoryPhrase;
  /** Who did it, for the interface to translate. */
  by: string;
  facts: HistoryPhrase[];
}

type Step = Pick<MoveKind, 'fromStageId' | 'toStageId' | 'movedBy'>;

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
/** What kept the base out, so that the agent has something to do. */
const STOPPING_BASES: readonly string[] = [
  BaseResult.BaseConflicts,
  BaseResult.BaseBlocked,
  BaseResult.BaseUnknown,
];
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
function stays(move: Step): boolean {
  return move.fromStageId !== '' && move.fromStageId === move.toStageId;
}

/** Whether an agent was done in its stage, and left the user its pull request to merge. */
export function waitsForMerge(move: Step | undefined): boolean {
  return !!move && stays(move) && move.movedBy === Mover.MoverAgent;
}

/**
 * Whether the task went from the agent to the user or the other way, where it
 * was. Lines written before acts were kept do not tell which.
 */
function changesHands(move: MoveKind): boolean {
  return stays(move) && move.movedBy === Mover.MoverUser && move.act !== Act.ActResumed;
}

function phrase(text: string, values: Record<string, string> = {}, failed = false): HistoryPhrase {
  return { text, values, failed };
}

function checksOf(move: MoveKind): HistoryPhrase {
  return phrase(CHECKS[move.checks] ?? '', {}, FAILURES.includes(move.checks));
}

function baseOf({ baseResult, baseBranch }: MoveKind): HistoryPhrase {
  const failed = STOPPING_BASES.includes(baseResult);
  return phrase(BASES[baseResult] ?? '', { branch: baseBranch }, failed);
}

/** What happened in a move. */
function whatHappened(move: MoveKind, workflows: readonly Workflow[]): HistoryPhrase {
  const stage = { stage: move.toStage };
  if (move.fromStage === '') {
    return phrase('Started in {stage}', stage);
  }
  if (!stays(move)) {
    const workflow = workflows.find(({ id }) => id === move.workflowId);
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

function factsOf(move: MoveKind, what: HistoryPhrase): HistoryPhrase[] {
  return [
    baseOf(move),
    phrase(move.baseStale ? 'Its remote could not be reached' : ''),
    checksOf(move),
    phrase(move.unconfined ? 'Outside the sandbox, as you allowed' : ''),
    phrase(move.stopped ? 'Came back too often' : '', {}, true),
  ].filter(({ text }) => text && text !== what.text);
}

/** Tells what a kind of event is, by the workflows as they are now. */
export function wordsOf(kind: MoveKind, workflows: readonly Workflow[]): EventWords {
  const what = whatHappened(kind, workflows);
  return { what, by: MOVERS[kind.movedBy] ?? '', facts: factsOf(kind, what) };
}

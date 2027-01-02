import {
  CheckResult,
  Entry,
  HoldReason,
  Owner,
  TestListState,
  type Stage,
  type TaskMove,
  type TestList,
} from '@backend/features/workflows';
import { waitsForAnswer, type FactoryTask } from './factory-task';
import { waitsForMerge } from './history-lines';
import type { NextStage } from './stage-paths';

/** Why a task is where it is, when its status does not say enough. */
export type Situation = 'checking' | 'paused' | 'stalled' | 'stopped' | 'toMerge' | 'empty';

/** What makes a task go on, beside writing to its agent. */
export type NextAction =
  'cancel' | 'continue' | 'merge' | 'sendBack' | 'move' | 'review' | 'terminal';

/** The one button of a task; a quiet one is there to use, but is not what to do now. */
export interface NextStep {
  action: NextAction;
  quiet?: boolean;
}

export function isForUser({ owner, stage }: FactoryTask): boolean {
  return owner === Owner.OwnerHuman && !stage.final;
}

/** What the branch of a task holds. */
export interface BranchState {
  /** Whether there is something to review; undefined until it is known. */
  changed: boolean | undefined;
  /** Whether it has a pull request that can be merged. */
  mergeable: boolean;
}

/** Whether the work of the stage is that of the user. */
function isReviewed(entry: FactoryTask): boolean {
  return isForUser(entry) && entry.stage.owner === Owner.OwnerHuman;
}

/** Returns nothing when there is nothing to add to the status. */
export function situationOf(
  entry: FactoryTask,
  moves: readonly TaskMove[],
  { changed, mergeable }: BranchState,
): Situation | undefined {
  if (waitsForAnswer(entry) || entry.look.working) {
    return undefined;
  }
  if (entry.checking) {
    return 'checking';
  }
  if (entry.hold) {
    return entry.hold.reason === HoldReason.HoldPaused ? 'paused' : 'stalled';
  }
  const last = moves.at(-1);
  if (!isForUser(entry)) {
    return undefined;
  }
  if (last?.stopped) {
    return 'stopped';
  }
  if (waitsForMerge(last)) {
    return changed === false && !mergeable ? 'empty' : 'toMerge';
  }
  // The cases of the user tell what is left to do, whatever changed.
  return changed === false && isReviewed(entry) && !entry.tests?.total ? 'empty' : undefined;
}

/** Whether the user tests the task now: its cases are then the thing to look at. */
export function isTested(entry: FactoryTask, list: TestList | undefined): boolean {
  const asked =
    entry.stage.owner === Owner.OwnerHuman &&
    !!entry.stage.testCases &&
    list?.state !== TestListState.TestsUnchanged;
  return (
    isForUser(entry) &&
    !entry.look.working &&
    !!list &&
    !list.nothingToTest &&
    (asked || (list.cases ?? []).length > 0)
  );
}

/** Whether a message asks something: its last paragraph has a question, in any of our languages. */
export function asksSomething(message: string): boolean {
  const last =
    message
      .trim()
      .split(/\n\s*\n/)
      .at(-1) ?? '';
  return /[?？؟]/.test(last);
}

/** What the next step depends on, beside the task. */
export interface Surroundings extends BranchState {
  situation: Situation | undefined;
  /** Whether its agent asks something only its terminal shows. */
  inTerminal: boolean;
  /** What its agent last said. */
  words: string;
  /** The stage whose agent fixes the cases that fail. */
  returnsTo: Stage | undefined;
  /** The stages an approval leads to. */
  onward: readonly NextStage[];
}

/** Returns nothing when there is only the agent to answer, or nothing to do. */
export function nextStepOf(entry: FactoryTask, around: Surroundings): NextStep | undefined {
  const { situation, words, mergeable, returnsTo, onward } = around;
  if (waitsForAnswer(entry)) {
    return around.inTerminal ? { action: 'terminal' } : undefined;
  }
  if (entry.tests && entry.tests.failed > 0 && returnsTo) {
    return { action: 'sendBack' };
  }
  switch (situation) {
    case 'checking':
      return { action: 'cancel', quiet: true };
    case 'paused':
      return { action: 'continue', quiet: true };
    case 'stalled': {
      const asks = entry.hold?.reason === HoldReason.HoldTurnEnded && asksSomething(words);
      return asks ? undefined : { action: 'continue' };
    }
    case 'stopped':
      return undefined;
    case 'toMerge':
      return mergeable ? { action: 'merge' } : reviewOf(around);
    case 'empty':
      // Nothing was done: moving on is possible, but is not what to do now.
      return onward.length === 1 ? { action: 'move', quiet: true } : undefined;
  }
  // A stage of an agent that the user took is theirs to work in.
  return isReviewed(entry) && !entry.look.working ? approvalOf(entry, around) : undefined;
}

/** A review waits until it is known that there is something to see. */
function reviewOf({ changed }: Surroundings): NextStep | undefined {
  return changed ? { action: 'review' } : undefined;
}

/** What approves the work of a stage of the user: quiet while some cases are not checked. */
function approvalOf(entry: FactoryTask, around: Surroundings): NextStep | undefined {
  const { mergeable, onward } = around;
  const next = onward.length === 1 ? onward[0].stage : undefined;
  const { total = 0, checked = 0 } = entry.tests ?? {};
  if (next && (total > 0 || !entry.task.worktreePath)) {
    // The merge moves the task there by itself.
    const endsOnMerge = next.final && next.entry === Entry.EntryPullRequestMerged;
    return {
      action: endsOnMerge && mergeable ? 'merge' : 'move',
      ...(checked < total && { quiet: true }),
    };
  }
  return entry.task.worktreePath ? reviewOf(around) : undefined;
}

/** What the agent told of its work, for a user who takes over or looks back at what was done. */
export function reportFor(entry: FactoryTask, moves: readonly TaskMove[]): TaskMove | undefined {
  if (entry.stage.final) {
    return moves.filter((move) => move.report).at(-1);
  }
  const arrival = moves
    .filter((move) => move.fromStageId !== move.toStageId || waitsForMerge(move))
    .at(-1);
  const forUser = entry.owner === Owner.OwnerHuman;
  return forUser && arrival?.report && arrival.toStageId === entry.stage.id ? arrival : undefined;
}

/** What the last checks of a task printed when they failed, for a user who has to decide. */
export function failedChecksOf(
  situation: Situation | undefined,
  moves: readonly TaskMove[],
): string {
  const last = moves.filter((move) => move.checks).at(-1);
  const failed = last?.checks === CheckResult.CheckFailed;
  return failed && (situation === 'stopped' || situation === 'stalled') ? last.output : '';
}

/** When a task came to the state it is in. */
export function sinceWhen(entry: FactoryTask, moves: readonly TaskMove[]): string {
  const rests = !entry.look.working && !waitsForAnswer(entry);
  const waits = rests && (isForUser(entry) || entry.stage.final);
  return entry.hold?.since || (waits && moves.at(-1)?.movedAt) || entry.task.updatedAt;
}

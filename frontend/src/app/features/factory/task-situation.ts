import { Entry, HoldReason, Owner, type Stage, type TaskMove } from '@backend/features/workflows';
import { waitsForAnswer, type FactoryTask } from './factory-task';
import { waitsForMerge } from './history-lines';
import type { NextStage } from './stage-paths';

/** Why a task is where it is, when its status does not say enough. */
export type Situation = 'checking' | 'paused' | 'stalled' | 'stopped' | 'toMerge' | 'taken';

/** What the user does next, of all they can do: the one button that stands out. */
export type MainAction = 'resume' | 'merge' | 'sendBack' | 'move' | 'review' | 'open';

function isForUser({ owner, stage }: FactoryTask): boolean {
  return owner === Owner.OwnerHuman && !stage.final;
}

/** Returns nothing when there is nothing to add to the status. */
export function situationOf(entry: FactoryTask, moves: readonly TaskMove[]): Situation | undefined {
  if (waitsForAnswer(entry)) {
    // Its question says it all.
    return undefined;
  }
  if (entry.checking) {
    return 'checking';
  }
  if (entry.hold) {
    return entry.hold.reason === HoldReason.HoldPaused ? 'paused' : 'stalled';
  }
  if (!isForUser(entry)) {
    return undefined;
  }
  const last = moves.at(-1);
  if (last?.stopped) {
    return 'stopped';
  }
  if (waitsForMerge(last)) {
    return 'toMerge';
  }
  return entry.stage.owner === Owner.OwnerAgent ? 'taken' : undefined;
}

/** What the main action depends on, beside the task. */
export interface Surroundings {
  situation: Situation | undefined;
  /** Whether the task has a pull request that can be merged. */
  mergeable: boolean;
  /** The stage whose agent fixes the cases that fail. */
  returnsTo: Stage | undefined;
  /** The stages an approval leads to. */
  onward: readonly NextStage[];
}

/** Returns nothing when the user has nothing to do, or a question to answer first. */
export function mainActionOf(entry: FactoryTask, around: Surroundings): MainAction | undefined {
  const { situation, mergeable, returnsTo, onward } = around;
  const { tests, task } = entry;
  if (waitsForAnswer(entry)) {
    return undefined;
  }
  if (tests && tests.failed > 0 && returnsTo) {
    return 'sendBack';
  }
  if (entry.look.working) {
    return undefined;
  }
  if (situation === 'stalled') {
    return 'resume';
  }
  if (!isForUser(entry)) {
    return entry.look.failed ? 'open' : undefined;
  }
  if (situation === 'toMerge' && mergeable) {
    return 'merge';
  }
  const next = onward.length === 1 ? onward[0].stage : undefined;
  if (next && tests && tests.total > 0 && tests.checked === tests.total && tests.failed === 0) {
    // The merge moves the task there by itself.
    const endsOnMerge = next.final && next.entry === Entry.EntryPullRequestMerged;
    return endsOnMerge && mergeable ? 'merge' : 'move';
  }
  return task.worktreePath ? 'review' : 'open';
}

/** What the agent told of its work, for a user who takes over. */
export function reportFor(entry: FactoryTask, moves: readonly TaskMove[]): TaskMove | undefined {
  const arrival = moves
    .filter((move) => move.fromStageId !== move.toStageId || waitsForMerge(move))
    .at(-1);
  const forUser = entry.owner === Owner.OwnerHuman || entry.stage.final;
  return forUser && arrival?.report && arrival.toStageId === entry.stage.id ? arrival : undefined;
}

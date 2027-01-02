import { TaskStatus } from '@backend/domain';
import { HoldReason } from '@backend/features/workflows';
import { waitsForAnswer, type FactoryTask } from './factory-task';
import type { Phrase } from './phrase';
import type { Situation } from './task-situation';

const HOLDS: Record<string, string> = {
  [HoldReason.HoldPaused]:
    'Automatic work is paused for now: the task goes on by itself once usage drops, if its agent still runs',
  [HoldReason.HoldNotTold]: 'The agent did not get its instruction for {stage}',
  [HoldReason.HoldStopped]: 'The agent stopped before finishing {stage}',
  [HoldReason.HoldTurnEnded]: 'The agent ended its turn without finishing {stage}',
  [HoldReason.HoldInterrupted]: 'Overdrive closed while the checks of the project ran',
};

const SITUATIONS: Partial<Record<Situation, string>> = {
  checking: 'The checks of its project run: the task moves on once they pass',
  stopped:
    'It came back to this stage too often, so it is your turn: see what blocks it, then move it or give it back to its agent',
  empty: 'This branch has no change: write to its agent, or move the task on all the same',
  toMerge: 'Its agent is done: merge its pull request to end the task, or ask for changes',
};

/** Why a task is where it is, in words; nothing when its status says it all. */
export function sentenceOf(
  entry: FactoryTask,
  situation: Situation | undefined,
): Phrase | undefined {
  const text = textOf(entry, situation);
  return text ? { text, values: { stage: entry.stage.name } } : undefined;
}

function textOf(entry: FactoryTask, situation: Situation | undefined): string {
  if (situation) {
    return SITUATIONS[situation] ?? HOLDS[entry.hold?.reason ?? ''] ?? '';
  }
  if (entry.look.working) {
    return 'Its agent is at work';
  }
  return entry.look.failed ? 'Its agent stopped on an error' : '';
}

/** Whether what the agent last said tells less than why the task waits. */
export function speaksForItself(entry: FactoryTask, situation: Situation | undefined): boolean {
  const { HoldNotTold, HoldInterrupted } = HoldReason;
  const unheard = entry.hold?.reason === HoldNotTold || entry.hold?.reason === HoldInterrupted;
  return situation === 'checking' || situation === 'paused' || (situation === 'stalled' && unheard);
}

/** Whether the next thing may be a message to the agent, rather than to test, merge or wait. */
export function takesAnswer(
  entry: FactoryTask,
  situation: Situation | undefined,
  tested: boolean,
): boolean {
  const interrupted = entry.hold?.reason === HoldReason.HoldInterrupted;
  const waits = situation === 'checking' || situation === 'paused' || situation === 'toMerge';
  const preparing = entry.task.status === TaskStatus.TaskStatusCreating;
  return (
    waitsForAnswer(entry) || !(entry.stage.final || tested || waits || interrupted || preparing)
  );
}
